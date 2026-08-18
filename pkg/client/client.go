package client

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"termchat/pkg/crypto"
	"termchat/pkg/protocol"
)

type Client struct {
	conn       net.Conn
	username   string
	serverAddr string
	incoming   chan protocol.Packet
	errChan    chan error
	outChan    chan []byte
	done       chan struct{}
	closeOnce  sync.Once

	InitialChannels []protocol.Channel
	InitialUsers    []protocol.User
}

// Connect dials the server and completes authentication handshake
func Connect(addr string, username string, statusMsg string) (*Client, error) {
	if !strings.Contains(addr, ":") {
		addr = addr + ":7777"
	}

	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("could not connect to %s: %w", addr, err)
	}

	c := &Client{
		conn:       conn,
		username:   username,
		serverAddr: addr,
		incoming:   make(chan protocol.Packet, 256),
		errChan:    make(chan error, 8),
		outChan:    make(chan []byte, 128),
		done:       make(chan struct{}),
	}

	// Send AUTH packet
	authPayload, _ := json.Marshal(protocol.AuthPayload{
		Username:  username,
		StatusMsg: statusMsg,
	})
	authPkt := protocol.Packet{
		Type:      protocol.TypeAuth,
		Sender:    username,
		Timestamp: time.Now(),
		Payload:   authPayload,
	}

	authBytes, _ := json.Marshal(authPkt)
	authBytes = append(authBytes, '\n')
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(authBytes); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to send auth: %w", err)
	}

	// Read AUTH response
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to read auth response: %w", err)
	}
	_ = conn.SetReadDeadline(time.Time{})
	_ = conn.SetWriteDeadline(time.Time{})

	var resp protocol.Packet
	if err := json.Unmarshal(line, &resp); err != nil {
		conn.Close()
		return nil, fmt.Errorf("invalid response from server: %w", err)
	}

	if resp.Type == protocol.TypeAuthError {
		conn.Close()
		return nil, fmt.Errorf("%s", resp.Content)
	}

	if resp.Type != protocol.TypeAuthSuccess {
		conn.Close()
		return nil, fmt.Errorf("unexpected server packet: %s", resp.Type)
	}

	var authSuccess protocol.AuthSuccessPayload
	if len(resp.Payload) > 0 {
		_ = json.Unmarshal(resp.Payload, &authSuccess)
		c.InitialChannels = authSuccess.Channels
		c.InitialUsers = authSuccess.Users
		if authSuccess.User.Username != "" {
			c.username = authSuccess.User.Username
		}
	}

	// Start reader and writer loops
	go c.readLoop(reader)
	go c.writeLoop()
	go c.pingLoop()

	return c, nil
}

func (c *Client) Username() string {
	return c.username
}

func (c *Client) SetLocalUsername(newNick string) {
	c.username = newNick
}

func (c *Client) Packets() <-chan protocol.Packet {
	return c.incoming
}

func (c *Client) Errors() <-chan error {
	return c.errChan
}

func (c *Client) readLoop(reader *bufio.Reader) {
	defer c.Close()

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err != io.EOF && !strings.Contains(err.Error(), "use of closed network connection") {
				select {
				case c.errChan <- err:
				default:
				}
			}
			return
		}

		var pkt protocol.Packet
		if err := json.Unmarshal(line, &pkt); err != nil {
			continue
		}

		select {
		case c.incoming <- pkt:
		case <-c.done:
			return
		}
	}
}

func (c *Client) writeLoop() {
	for {
		select {
		case <-c.done:
			return
		case data := <-c.outChan:
			_ = c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := c.conn.Write(data); err != nil {
				c.Close()
				return
			}
		}
	}
}

func (c *Client) pingLoop() {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			_ = c.sendPacket(protocol.Packet{
				Type:      protocol.TypePing,
				Timestamp: time.Now(),
			})
		}
	}
}

func (c *Client) sendPacket(pkt protocol.Packet) error {
	data, err := json.Marshal(pkt)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	select {
	case c.outChan <- data:
		return nil
	case <-c.done:
		return fmt.Errorf("connection closed")
	}
}

// SendMessage sends a chat message to a channel or user
func (c *Client) SendMessage(target, content string) error {
	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeMessage,
		Sender:    c.username,
		Target:    target,
		Content:   content,
		Timestamp: time.Now(),
	})
}

// SendEncryptedMessage encrypts and sends a message
func (c *Client) SendEncryptedMessage(target, content, passphrase string) error {
	key := crypto.DeriveKey(passphrase)
	encryptedContent, err := crypto.Encrypt(content, key)
	if err != nil {
		return fmt.Errorf("encryption error: %w", err)
	}

	return c.sendPacket(protocol.Packet{
		Type:        protocol.TypeMessage,
		Sender:      c.username,
		Target:      target,
		Content:     encryptedContent,
		Timestamp:   time.Now(),
		IsEncrypted: true,
	})
}

// RequestHistory queries the server for message history
func (c *Client) RequestHistory(target string) error {
	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeReqHistory,
		Sender:    c.username,
		Target:    target,
		Timestamp: time.Now(),
	})
}

// CreateChannel requests creation of a new channel
func (c *Client) CreateChannel(name, topic, password string) error {
	payload, _ := json.Marshal(protocol.CreateChannelPayload{
		Name:     name,
		Topic:    topic,
		Password: password,
	})

	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeCreateChannel,
		Sender:    c.username,
		Target:    topic,
		Content:   name,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}

// UnlockChannel unlocks a password protected room
func (c *Client) UnlockChannel(name, password string) error {
	payload, _ := json.Marshal(protocol.UnlockChannelPayload{
		Name:     name,
		Password: password,
	})

	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeUnlockChannel,
		Sender:    c.username,
		Target:    name,
		Content:   password,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}

// CreatePoll sends a new poll
func (c *Client) CreatePoll(channel, question string, optionTexts []string) error {
	var opts []protocol.PollOption
	for i, text := range optionTexts {
		opts = append(opts, protocol.PollOption{
			ID:    i + 1,
			Text:  text,
			Votes: []string{},
		})
	}

	poll := protocol.Poll{
		Channel:  channel,
		Question: question,
		Options:  opts,
	}

	pollBytes, _ := json.Marshal(poll)
	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypePoll,
		Sender:    c.username,
		Target:    channel,
		Content:   question,
		Timestamp: time.Now(),
		Payload:   pollBytes,
	})
}

// Vote casts a vote on a poll
func (c *Client) Vote(pollID string, optionID int) error {
	payload, _ := json.Marshal(protocol.VotePayload{
		PollID:   pollID,
		OptionID: optionID,
		Username: c.username,
	})

	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeVote,
		Sender:    c.username,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}

// React adds or removes a reaction on a message
func (c *Client) React(messageID, target, emoji string) error {
	payload, _ := json.Marshal(protocol.ReactionPayload{
		MessageID: messageID,
		Target:    target,
		Emoji:     emoji,
		Username:  c.username,
	})

	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeReaction,
		ID:        messageID,
		Sender:    c.username,
		Target:    target,
		Content:   emoji,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}

// ShareFile uploads a snippet or file attachment
func (c *Client) ShareFile(target, filename, content, language string) error {
	file := protocol.FileAttachment{
		Filename: filename,
		Size:     int64(len(content)),
		Content:  content,
		Language: language,
	}

	payload, _ := json.Marshal(file)
	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeFileShare,
		Sender:    c.username,
		Target:    target,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}

// SetStatus updates status and optional status message
func (c *Client) SetStatus(status, statusMsg string) error {
	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeUserStatus,
		Sender:    c.username,
		Target:    statusMsg,
		Content:   status,
		Timestamp: time.Now(),
	})
}

// SetNickname requests a nickname change
func (c *Client) SetNickname(newNick string) error {
	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeNickChange,
		Sender:    c.username,
		Content:   newNick,
		Timestamp: time.Now(),
	})
}

// SendTyping sends typing indicator
func (c *Client) SendTyping(target string, isTyping bool) error {
	content := "false"
	if isTyping {
		content = "true"
	}
	return c.sendPacket(protocol.Packet{
		Type:      protocol.TypeTyping,
		Sender:    c.username,
		Target:    target,
		Content:   content,
		Timestamp: time.Now(),
	})
}

// Close gracefully closes the client
func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}
