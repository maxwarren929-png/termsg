package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"termchat/pkg/crypto"
	"termchat/pkg/protocol"
	"termchat/pkg/storage"
)

type ClientSession struct {
	conn             net.Conn
	username         string
	status           string
	statusMsg        string
	joinedAt         time.Time
	unlockedChannels map[string]bool // channel -> unlocked
	out              chan []byte
	done             chan struct{}
	once             sync.Once
}

func (c *ClientSession) Send(pkt protocol.Packet) error {
	data, err := json.Marshal(pkt)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	select {
	case c.out <- data:
		return nil
	case <-c.done:
		return fmt.Errorf("session closed")
	case <-time.After(2 * time.Second):
		return fmt.Errorf("send timeout")
	}
}

func (c *ClientSession) Close() {
	c.once.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

type Server struct {
	addr     string
	listener net.Listener
	storage  *storage.Storage

	mu       sync.RWMutex
	clients  map[string]*ClientSession // username -> session
	shutdown chan struct{}
}

func NewServer(addr string, dbPath string) (*Server, error) {
	st, err := storage.NewStorage(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to init storage: %w", err)
	}

	return &Server{
		addr:     addr,
		storage:  st,
		clients:  make(map[string]*ClientSession),
		shutdown: make(chan struct{}),
	}, nil
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.addr, err)
	}
	s.listener = ln
	log.Printf("TermChat TCP server listening on %s\n", s.addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-s.shutdown:
				return nil
			default:
				log.Printf("Accept error: %v\n", err)
				continue
			}
		}

		go s.handleConnection(conn)
	}
}

func (s *Server) Stop() error {
	close(s.shutdown)
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.mu.Lock()
	for _, client := range s.clients {
		client.Close()
	}
	s.mu.Unlock()
	return s.storage.Close()
}

func (s *Server) handleConnection(conn net.Conn) {
	reader := bufio.NewReader(conn)

	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	line, err := reader.ReadBytes('\n')
	if err != nil {
		conn.Close()
		return
	}
	_ = conn.SetReadDeadline(time.Time{})

	var authPkt protocol.Packet
	if err := json.Unmarshal(line, &authPkt); err != nil || authPkt.Type != protocol.TypeAuth {
		s.sendDirectErr(conn, "Invalid authentication handshake")
		conn.Close()
		return
	}

	var authPayload protocol.AuthPayload
	if len(authPkt.Payload) > 0 {
		_ = json.Unmarshal(authPkt.Payload, &authPayload)
	}
	if authPayload.Username == "" {
		authPayload.Username = authPkt.Sender
	}

	username := strings.TrimSpace(authPayload.Username)
	if username == "" || len(username) > 24 || strings.ContainsAny(username, " \t\r\n@#") {
		s.sendDirectErr(conn, "Invalid username: alphanumeric characters only (max 24)")
		conn.Close()
		return
	}

	s.mu.Lock()
	if _, exists := s.clients[username]; exists {
		s.mu.Unlock()
		s.sendDirectErr(conn, fmt.Sprintf("Username '%s' is already in use", username))
		conn.Close()
		return
	}

	session := &ClientSession{
		conn:             conn,
		username:         username,
		status:           "online",
		statusMsg:        authPayload.StatusMsg,
		joinedAt:         time.Now(),
		unlockedChannels: make(map[string]bool),
		out:              make(chan []byte, 128),
		done:             make(chan struct{}),
	}
	s.clients[username] = session
	s.mu.Unlock()

	log.Printf("Client connected: %s from %s\n", username, conn.RemoteAddr())

	go func() {
		for {
			select {
			case <-session.done:
				return
			case data := <-session.out:
				_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
				if _, err := conn.Write(data); err != nil {
					session.Close()
					return
				}
			}
		}
	}()

	channels, err := s.storage.GetChannels()
	if err != nil {
		channels = []protocol.Channel{
			{Name: "#general", Topic: "General chat"},
		}
	}

	s.mu.RLock()
	var users []protocol.User
	for _, cl := range s.clients {
		users = append(users, protocol.User{
			Username:  cl.username,
			Status:    cl.status,
			StatusMsg: cl.statusMsg,
			JoinedAt:  cl.joinedAt,
		})
	}
	s.mu.RUnlock()

	authSuccessPayload, _ := json.Marshal(protocol.AuthSuccessPayload{
		User: protocol.User{
			Username:  session.username,
			Status:    session.status,
			StatusMsg: session.statusMsg,
			JoinedAt:  session.joinedAt,
		},
		Channels: channels,
		Users:    users,
	})

	_ = session.Send(protocol.Packet{
		Type:      protocol.TypeAuthSuccess,
		Timestamp: time.Now(),
		Payload:   authSuccessPayload,
	})

	joinedUserPayload, _ := json.Marshal(protocol.User{
		Username:  session.username,
		Status:    session.status,
		StatusMsg: session.statusMsg,
		JoinedAt:  session.joinedAt,
	})
	s.broadcastExcept(session.username, protocol.Packet{
		Type:      protocol.TypeUserJoined,
		Sender:    session.username,
		Timestamp: time.Now(),
		Payload:   joinedUserPayload,
	})

	welcomeMsg := protocol.Message{
		ID:        uuid.New().String(),
		Sender:    "System",
		Target:    "#general",
		Content:   fmt.Sprintf("* %s joined the server.", session.username),
		Timestamp: time.Now(),
		IsSystem:  true,
	}
	_ = s.storage.SaveMessage(welcomeMsg)
	s.broadcast(protocol.Packet{
		Type:      protocol.TypeMessage,
		Sender:    "System",
		Target:    "#general",
		Content:   welcomeMsg.Content,
		Timestamp: welcomeMsg.Timestamp,
		ID:        welcomeMsg.ID,
		IsSystem:  true,
	})

	defer func() {
		session.Close()
		s.mu.Lock()
		delete(s.clients, username)
		s.mu.Unlock()

		log.Printf("Client disconnected: %s\n", username)

		s.broadcast(protocol.Packet{
			Type:      protocol.TypeUserLeft,
			Sender:    username,
			Timestamp: time.Now(),
		})

		leaveMsg := protocol.Message{
			ID:        uuid.New().String(),
			Sender:    "System",
			Target:    "#general",
			Content:   fmt.Sprintf("* %s left the server.", username),
			Timestamp: time.Now(),
			IsSystem:  true,
		}
		_ = s.storage.SaveMessage(leaveMsg)
		s.broadcast(protocol.Packet{
			Type:      protocol.TypeMessage,
			Sender:    "System",
			Target:    "#general",
			Content:   leaveMsg.Content,
			Timestamp: leaveMsg.Timestamp,
			ID:        leaveMsg.ID,
			IsSystem:  true,
		})
	}()

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err != io.EOF && !strings.Contains(err.Error(), "use of closed network connection") {
				log.Printf("[%s] Read error: %v\n", username, err)
			}
			break
		}

		var pkt protocol.Packet
		if err := json.Unmarshal(line, &pkt); err != nil {
			continue
		}

		s.processPacket(session, pkt)
	}
}

func (s *Server) processPacket(session *ClientSession, pkt protocol.Packet) {
	switch pkt.Type {
	case protocol.TypeMessage:
		s.handleChatMessage(session, pkt)

	case protocol.TypeReqHistory:
		s.handleReqHistory(session, pkt)

	case protocol.TypeCreateChannel:
		s.handleCreateChannel(session, pkt)

	case protocol.TypeUnlockChannel:
		s.handleUnlockChannel(session, pkt)

	case protocol.TypePoll:
		s.handleCreatePoll(session, pkt)

	case protocol.TypeVote:
		s.handleVote(session, pkt)

	case protocol.TypeReaction:
		s.handleReaction(session, pkt)

	case protocol.TypeFileShare:
		s.handleFileShare(session, pkt)

	case protocol.TypeUserStatus:
		s.handleUserStatus(session, pkt)

	case protocol.TypeNickChange:
		s.handleNickChange(session, pkt)

	case protocol.TypeTyping:
		s.handleTyping(session, pkt)

	case protocol.TypePing:
		_ = session.Send(protocol.Packet{Type: protocol.TypePong, Timestamp: time.Now()})
	}
}

func (s *Server) isChannelAuthorized(session *ClientSession, channel string) bool {
	if strings.HasPrefix(channel, "@") {
		return true
	}
	hash, err := s.storage.GetChannelPasswordHash(channel)
	if err != nil || hash == "" {
		return true
	}
	return session.unlockedChannels[channel]
}

func (s *Server) handleChatMessage(session *ClientSession, pkt protocol.Packet) {
	content := strings.TrimSpace(pkt.Content)
	if content == "" {
		return
	}

	target := strings.TrimSpace(pkt.Target)
	if target == "" {
		target = "#general"
	}

	if !s.isChannelAuthorized(session, target) {
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Target:  target,
			Content: "[LOCKED] This channel is password-protected. Unlock with /unlock <#channel> <password>",
		})
		return
	}

	msgID := uuid.New().String()
	timestamp := time.Now()
	isDM := strings.HasPrefix(target, "@")

	msg := protocol.Message{
		ID:          msgID,
		Sender:      session.username,
		Target:      target,
		Content:     content,
		Timestamp:   timestamp,
		IsDM:        isDM,
		IsEncrypted: pkt.IsEncrypted,
	}

	_ = s.storage.SaveMessage(msg)

	outPkt := protocol.Packet{
		Type:        protocol.TypeMessage,
		ID:          msgID,
		Sender:      session.username,
		Target:      target,
		Content:     content,
		Timestamp:   timestamp,
		IsEncrypted: pkt.IsEncrypted,
	}

	if isDM {
		recipientName := strings.TrimPrefix(target, "@")
		s.mu.RLock()
		recipientSession, ok := s.clients[recipientName]
		s.mu.RUnlock()

		_ = session.Send(outPkt)

		if ok && recipientSession != session {
			dmPkt := outPkt
			dmPkt.Target = "@" + session.username
			_ = recipientSession.Send(dmPkt)
		} else if !ok {
			_ = session.Send(protocol.Packet{
				Type:      protocol.TypeSystem,
				Target:    target,
				Content:   fmt.Sprintf("[INFO] User @%s is offline. Message saved to history.", recipientName),
				Timestamp: time.Now(),
			})
		}
	} else {
		s.broadcastToChannel(target, outPkt)
	}
}

func (s *Server) handleReqHistory(session *ClientSession, pkt protocol.Packet) {
	target := pkt.Target
	if target == "" {
		target = "#general"
	}

	if !s.isChannelAuthorized(session, target) {
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Target:  target,
			Content: "[LOCKED] This channel is locked. Unlock with: /unlock <#channel> <password>",
		})
		return
	}

	var messages []protocol.Message
	var err error

	if strings.HasPrefix(target, "@") {
		messages, err = s.storage.GetDMHistory(session.username, target, 100)
	} else {
		messages, err = s.storage.GetRecentMessages(target, 100)
	}

	if err != nil {
		log.Printf("Error fetching history for %s: %v\n", target, err)
		return
	}

	historyPayload, _ := json.Marshal(protocol.HistoryPayload{
		Target:   target,
		Messages: messages,
	})

	_ = session.Send(protocol.Packet{
		Type:      protocol.TypeHistory,
		Target:    target,
		Timestamp: time.Now(),
		Payload:   historyPayload,
	})
}

func (s *Server) handleCreateChannel(session *ClientSession, pkt protocol.Packet) {
	var payload protocol.CreateChannelPayload
	if len(pkt.Payload) > 0 {
		_ = json.Unmarshal(pkt.Payload, &payload)
	}
	if payload.Name == "" {
		payload.Name = pkt.Content
	}
	if payload.Topic == "" {
		payload.Topic = pkt.Target
	}

	chName := strings.TrimSpace(payload.Name)
	if !strings.HasPrefix(chName, "#") {
		chName = "#" + chName
	}
	chName = strings.ToLower(chName)

	if len(chName) < 2 || len(chName) > 25 || strings.ContainsAny(chName, " \t\r\n@!") {
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Content: "Invalid channel name format (use #alphanumeric)",
		})
		return
	}

	var passHash string
	if payload.Password != "" {
		passHash = crypto.HashPassword(payload.Password)
	}

	if err := s.storage.CreateChannel(chName, payload.Topic, passHash); err != nil {
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Content: fmt.Sprintf("Channel %s already exists or failed to create", chName),
		})
		return
	}

	if passHash != "" {
		session.unlockedChannels[chName] = true
	}

	channels, _ := s.storage.GetChannels()
	chListPayload, _ := json.Marshal(channels)

	s.broadcast(protocol.Packet{
		Type:      protocol.TypeChannelList,
		Timestamp: time.Now(),
		Payload:   chListPayload,
	})

	announcement := fmt.Sprintf("* Channel %s was created by %s", chName, session.username)
	if passHash != "" {
		announcement += " [Protected]"
	}

	s.broadcast(protocol.Packet{
		Type:      protocol.TypeMessage,
		Sender:    "System",
		Target:    "#general",
		Content:   announcement,
		Timestamp: time.Now(),
		IsSystem:  true,
	})
}

func (s *Server) handleUnlockChannel(session *ClientSession, pkt protocol.Packet) {
	var payload protocol.UnlockChannelPayload
	if len(pkt.Payload) > 0 {
		_ = json.Unmarshal(pkt.Payload, &payload)
	}
	if payload.Name == "" {
		payload.Name = pkt.Target
		payload.Password = pkt.Content
	}

	chName := payload.Name
	if !strings.HasPrefix(chName, "#") {
		chName = "#" + chName
	}

	storedHash, err := s.storage.GetChannelPasswordHash(chName)
	if err != nil || storedHash == "" {
		session.unlockedChannels[chName] = true
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Target:  chName,
			Content: fmt.Sprintf("Channel %s is now accessible.", chName),
		})
		s.handleReqHistory(session, protocol.Packet{Target: chName})
		return
	}

	if crypto.VerifyPassword(payload.Password, storedHash) {
		session.unlockedChannels[chName] = true
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Target:  chName,
			Content: fmt.Sprintf("Channel %s unlocked successfully.", chName),
		})
		s.handleReqHistory(session, protocol.Packet{Target: chName})
	} else {
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Target:  chName,
			Content: "[ERROR] Incorrect channel password.",
		})
	}
}

func (s *Server) handleCreatePoll(session *ClientSession, pkt protocol.Packet) {
	var poll protocol.Poll
	if err := json.Unmarshal(pkt.Payload, &poll); err != nil {
		return
	}

	poll.ID = uuid.New().String()
	poll.Creator = session.username
	poll.CreatedAt = time.Now()
	if poll.Channel == "" {
		poll.Channel = pkt.Target
	}

	_ = s.storage.SavePoll(&poll)

	msgID := uuid.New().String()
	msg := protocol.Message{
		ID:        msgID,
		Sender:    session.username,
		Target:    poll.Channel,
		Content:   fmt.Sprintf("POLL: %s", poll.Question),
		Timestamp: time.Now(),
		Poll:      &poll,
	}
	_ = s.storage.SaveMessage(msg)

	pollBytes, _ := json.Marshal(poll)
	s.broadcastToChannel(poll.Channel, protocol.Packet{
		Type:      protocol.TypePoll,
		ID:        msgID,
		Sender:    session.username,
		Target:    poll.Channel,
		Content:   poll.Question,
		Timestamp: msg.Timestamp,
		Payload:   pollBytes,
	})
}

func (s *Server) handleVote(session *ClientSession, pkt protocol.Packet) {
	var payload protocol.VotePayload
	if err := json.Unmarshal(pkt.Payload, &payload); err != nil {
		return
	}
	payload.Username = session.username

	poll, err := s.storage.VotePoll(payload.PollID, payload.OptionID, session.username)
	if err != nil {
		return
	}

	pollBytes, _ := json.Marshal(poll)
	s.broadcastToChannel(poll.Channel, protocol.Packet{
		Type:      protocol.TypePoll,
		ID:        payload.PollID,
		Sender:    session.username,
		Target:    poll.Channel,
		Content:   poll.Question,
		Timestamp: time.Now(),
		Payload:   pollBytes,
	})
}

func (s *Server) handleReaction(session *ClientSession, pkt protocol.Packet) {
	var payload protocol.ReactionPayload
	if err := json.Unmarshal(pkt.Payload, &payload); err != nil {
		return
	}
	payload.Username = session.username

	updatedMsg, err := s.storage.AddReaction(payload.MessageID, payload.Emoji, session.username)
	if err != nil {
		return
	}

	reactionsBytes, _ := json.Marshal(updatedMsg.Reactions)
	s.broadcast(protocol.Packet{
		Type:      protocol.TypeReaction,
		ID:        payload.MessageID,
		Sender:    session.username,
		Target:    updatedMsg.Target,
		Content:   payload.Emoji,
		Timestamp: time.Now(),
		Payload:   reactionsBytes,
	})
}

func (s *Server) handleFileShare(session *ClientSession, pkt protocol.Packet) {
	var file protocol.FileAttachment
	if err := json.Unmarshal(pkt.Payload, &file); err != nil {
		return
	}
	file.ID = uuid.New().String()
	_ = s.storage.SaveFile(&file)

	msgID := uuid.New().String()
	msg := protocol.Message{
		ID:        msgID,
		Sender:    session.username,
		Target:    pkt.Target,
		Content:   fmt.Sprintf("Shared file: **%s** (%d bytes)", file.Filename, file.Size),
		Timestamp: time.Now(),
		File:      &file,
	}
	_ = s.storage.SaveMessage(msg)

	fileBytes, _ := json.Marshal(file)
	s.broadcastToChannel(pkt.Target, protocol.Packet{
		Type:      protocol.TypeFileShare,
		ID:        msgID,
		Sender:    session.username,
		Target:    pkt.Target,
		Content:   msg.Content,
		Timestamp: msg.Timestamp,
		Payload:   fileBytes,
	})
}

func (s *Server) handleUserStatus(session *ClientSession, pkt protocol.Packet) {
	status := strings.TrimSpace(pkt.Content)
	statusMsg := strings.TrimSpace(pkt.Target)

	if status != "" {
		session.status = status
	}
	session.statusMsg = statusMsg

	payload, _ := json.Marshal(protocol.User{
		Username:  session.username,
		Status:    session.status,
		StatusMsg: session.statusMsg,
		JoinedAt:  session.joinedAt,
	})

	s.broadcast(protocol.Packet{
		Type:      protocol.TypeUserStatus,
		Sender:    session.username,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}

func (s *Server) handleNickChange(session *ClientSession, pkt protocol.Packet) {
	newNick := strings.TrimSpace(pkt.Content)
	if newNick == "" || len(newNick) > 24 || strings.ContainsAny(newNick, " \t\r\n@#") {
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Content: "Invalid nickname: alphanumeric characters only (max 24)",
		})
		return
	}

	s.mu.Lock()
	if _, exists := s.clients[newNick]; exists {
		s.mu.Unlock()
		_ = session.Send(protocol.Packet{
			Type:    protocol.TypeSystem,
			Content: fmt.Sprintf("Nickname '%s' is already in use", newNick),
		})
		return
	}

	oldNick := session.username
	delete(s.clients, oldNick)
	session.username = newNick
	s.clients[newNick] = session
	s.mu.Unlock()

	s.broadcast(protocol.Packet{
		Type:      protocol.TypeNickChange,
		Sender:    oldNick,
		Content:   newNick,
		Timestamp: time.Now(),
	})

	s.broadcast(protocol.Packet{
		Type:      protocol.TypeMessage,
		Sender:    "System",
		Target:    "#general",
		Content:   fmt.Sprintf("* %s is now known as %s.", oldNick, newNick),
		Timestamp: time.Now(),
		IsSystem:  true,
	})
}

func (s *Server) handleTyping(session *ClientSession, pkt protocol.Packet) {
	target := pkt.Target
	if target == "" {
		return
	}

	typingPayload, _ := json.Marshal(protocol.TypingPayload{
		Username: session.username,
		Target:   target,
		IsTyping: pkt.Content == "true",
	})

	outPkt := protocol.Packet{
		Type:      protocol.TypeTyping,
		Sender:    session.username,
		Target:    target,
		Timestamp: time.Now(),
		Payload:   typingPayload,
	}

	if strings.HasPrefix(target, "@") {
		recipientName := strings.TrimPrefix(target, "@")
		s.mu.RLock()
		recipient, ok := s.clients[recipientName]
		s.mu.RUnlock()
		if ok && recipient != session {
			outPkt.Target = "@" + session.username
			_ = recipient.Send(outPkt)
		}
	} else {
		s.broadcastExcept(session.username, outPkt)
	}
}

func (s *Server) broadcast(pkt protocol.Packet) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		_ = client.Send(pkt)
	}
}

func (s *Server) broadcastToChannel(channel string, pkt protocol.Packet) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		if s.isChannelAuthorized(client, channel) {
			_ = client.Send(pkt)
		}
	}
}

func (s *Server) broadcastExcept(excludeUser string, pkt protocol.Packet) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for username, client := range s.clients {
		if username != excludeUser {
			_ = client.Send(pkt)
		}
	}
}

func (s *Server) sendDirectErr(conn net.Conn, errMsg string) {
	pkt := protocol.Packet{
		Type:      protocol.TypeAuthError,
		Content:   errMsg,
		Timestamp: time.Now(),
	}
	data, _ := json.Marshal(pkt)
	data = append(data, '\n')
	_, _ = conn.Write(data)
}
