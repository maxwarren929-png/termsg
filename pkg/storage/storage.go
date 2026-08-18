package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
	"termchat/pkg/protocol"
)

type Storage struct {
	db *sql.DB
	mu sync.RWMutex
}

// NewStorage initializes SQLite database and runs migrations
func NewStorage(dbPath string) (*Storage, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Optimize SQLite settings for fast concurrent reads/writes
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			return nil, fmt.Errorf("failed to set pragma (%s): %w", pragma, err)
		}
	}

	s := &Storage{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return s, nil
}

func (s *Storage) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS channels (
			name TEXT PRIMARY KEY,
			topic TEXT,
			password_hash TEXT DEFAULT '',
			created_at DATETIME
		);`,
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			sender TEXT NOT NULL,
			target TEXT NOT NULL,
			content TEXT NOT NULL,
			timestamp DATETIME NOT NULL,
			is_dm BOOLEAN NOT NULL DEFAULT 0,
			is_system BOOLEAN NOT NULL DEFAULT 0,
			is_encrypted BOOLEAN NOT NULL DEFAULT 0,
			poll_json TEXT DEFAULT '',
			file_json TEXT DEFAULT '',
			reactions_json TEXT DEFAULT '{}'
		);`,
		`CREATE TABLE IF NOT EXISTS polls (
			id TEXT PRIMARY KEY,
			creator TEXT NOT NULL,
			channel TEXT NOT NULL,
			question TEXT NOT NULL,
			options_json TEXT NOT NULL,
			created_at DATETIME NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS files (
			id TEXT PRIMARY KEY,
			filename TEXT NOT NULL,
			size INTEGER NOT NULL,
			content TEXT NOT NULL,
			language TEXT DEFAULT '',
			created_at DATETIME NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_messages_target_timestamp ON messages(target, timestamp);`,
		`CREATE INDEX IF NOT EXISTS idx_messages_sender_target ON messages(sender, target);`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}

	// Migrations for existing tables (if columns missing)
	_, _ = s.db.Exec(`ALTER TABLE channels ADD COLUMN password_hash TEXT DEFAULT '';`)
	_, _ = s.db.Exec(`ALTER TABLE messages ADD COLUMN is_encrypted BOOLEAN NOT NULL DEFAULT 0;`)
	_, _ = s.db.Exec(`ALTER TABLE messages ADD COLUMN poll_json TEXT DEFAULT '';`)
	_, _ = s.db.Exec(`ALTER TABLE messages ADD COLUMN file_json TEXT DEFAULT '';`)
	_, _ = s.db.Exec(`ALTER TABLE messages ADD COLUMN reactions_json TEXT DEFAULT '{}';`)

	// Insert default channels if none exist
	defaultChannels := []struct {
		name  string
		topic string
	}{
		{"#general", "Default channel for friendly chats and greetings"},
		{"#dev", "Coding, debugging, architecture, and technology discussions"},
		{"#random", "Memes, off-topic fun, and casual banter"},
		{"#lounge", "Chill vibes and hanging out"},
	}

	for _, ch := range defaultChannels {
		_, _ = s.db.Exec(`INSERT OR IGNORE INTO channels (name, topic, password_hash, created_at) VALUES (?, ?, '', ?)`,
			ch.name, ch.topic, time.Now())
	}

	return nil
}

// SaveMessage stores a message in SQLite
func (s *Storage) SaveMessage(msg protocol.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var pollJSON, fileJSON, reactionsJSON string
	if msg.Poll != nil {
		b, _ := json.Marshal(msg.Poll)
		pollJSON = string(b)
	}
	if msg.File != nil {
		b, _ := json.Marshal(msg.File)
		fileJSON = string(b)
	}
	if len(msg.Reactions) > 0 {
		b, _ := json.Marshal(msg.Reactions)
		reactionsJSON = string(b)
	} else {
		reactionsJSON = "{}"
	}

	query := `INSERT OR REPLACE INTO messages (id, sender, target, content, timestamp, is_dm, is_system, is_encrypted, poll_json, file_json, reactions_json) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.Exec(query, msg.ID, msg.Sender, msg.Target, msg.Content, msg.Timestamp, msg.IsDM, msg.IsSystem, msg.IsEncrypted, pollJSON, fileJSON, reactionsJSON)
	return err
}

func parseMessageRow(id, sender, target, content string, timestamp time.Time, isDM, isSystem, isEncrypted bool, pollJSON, fileJSON, reactionsJSON string) protocol.Message {
	m := protocol.Message{
		ID:          id,
		Sender:      sender,
		Target:      target,
		Content:     content,
		Timestamp:   timestamp,
		IsDM:        isDM,
		IsSystem:    isSystem,
		IsEncrypted: isEncrypted,
		Reactions:   make(map[string][]string),
	}

	if pollJSON != "" {
		var poll protocol.Poll
		if err := json.Unmarshal([]byte(pollJSON), &poll); err == nil {
			m.Poll = &poll
		}
	}

	if fileJSON != "" {
		var file protocol.FileAttachment
		if err := json.Unmarshal([]byte(fileJSON), &file); err == nil {
			m.File = &file
		}
	}

	if reactionsJSON != "" && reactionsJSON != "{}" {
		_ = json.Unmarshal([]byte(reactionsJSON), &m.Reactions)
	}

	return m
}

// GetRecentMessages fetches the latest messages for a channel
func (s *Storage) GetRecentMessages(target string, limit int) ([]protocol.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 100
	}

	query := `SELECT id, sender, target, content, timestamp, is_dm, is_system, is_encrypted, poll_json, file_json, reactions_json 
	          FROM messages 
	          WHERE target = ? 
	          ORDER BY timestamp DESC 
	          LIMIT ?`

	rows, err := s.db.Query(query, target, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []protocol.Message
	for rows.Next() {
		var id, sender, tgt, content, pJSON, fJSON, rJSON string
		var timestamp time.Time
		var isDM, isSystem, isEncrypted bool

		if err := rows.Scan(&id, &sender, &tgt, &content, &timestamp, &isDM, &isSystem, &isEncrypted, &pJSON, &fJSON, &rJSON); err != nil {
			return nil, err
		}
		messages = append(messages, parseMessageRow(id, sender, tgt, content, timestamp, isDM, isSystem, isEncrypted, pJSON, fJSON, rJSON))
	}

	// Reverse to get chronological order (oldest -> newest)
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// GetDMHistory retrieves message history between two users
func (s *Storage) GetDMHistory(user1, user2 string, limit int) ([]protocol.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 100
	}

	u1Handle := "@" + strings.TrimPrefix(user1, "@")
	u2Handle := "@" + strings.TrimPrefix(user2, "@")
	u1Name := strings.TrimPrefix(user1, "@")
	u2Name := strings.TrimPrefix(user2, "@")

	query := `SELECT id, sender, target, content, timestamp, is_dm, is_system, is_encrypted, poll_json, file_json, reactions_json 
	          FROM messages 
	          WHERE is_dm = 1 AND (
	              (sender = ? AND target = ?) OR 
	              (sender = ? AND target = ?)
	          )
	          ORDER BY timestamp DESC 
	          LIMIT ?`

	rows, err := s.db.Query(query, u1Name, u2Handle, u2Name, u1Handle, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []protocol.Message
	for rows.Next() {
		var id, sender, tgt, content, pJSON, fJSON, rJSON string
		var timestamp time.Time
		var isDM, isSystem, isEncrypted bool

		if err := rows.Scan(&id, &sender, &tgt, &content, &timestamp, &isDM, &isSystem, &isEncrypted, &pJSON, &fJSON, &rJSON); err != nil {
			return nil, err
		}
		messages = append(messages, parseMessageRow(id, sender, tgt, content, timestamp, isDM, isSystem, isEncrypted, pJSON, fJSON, rJSON))
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// AddReaction adds or toggles an emoji reaction on a message
func (s *Storage) AddReaction(msgID, emoji, username string) (*protocol.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var id, sender, target, content, pJSON, fJSON, rJSON string
	var timestamp time.Time
	var isDM, isSystem, isEncrypted bool

	query := `SELECT id, sender, target, content, timestamp, is_dm, is_system, is_encrypted, poll_json, file_json, reactions_json 
	          FROM messages WHERE id = ?`
	err := s.db.QueryRow(query, msgID).Scan(&id, &sender, &target, &content, &timestamp, &isDM, &isSystem, &isEncrypted, &pJSON, &fJSON, &rJSON)
	if err != nil {
		return nil, err
	}

	msg := parseMessageRow(id, sender, target, content, timestamp, isDM, isSystem, isEncrypted, pJSON, fJSON, rJSON)
	if msg.Reactions == nil {
		msg.Reactions = make(map[string][]string)
	}

	// Toggle reaction
	users := msg.Reactions[emoji]
	found := false
	var updatedUsers []string
	for _, u := range users {
		if u == username {
			found = true
		} else {
			updatedUsers = append(updatedUsers, u)
		}
	}
	if !found {
		updatedUsers = append(updatedUsers, username)
	}

	if len(updatedUsers) > 0 {
		msg.Reactions[emoji] = updatedUsers
	} else {
		delete(msg.Reactions, emoji)
	}

	reactionsBytes, _ := json.Marshal(msg.Reactions)
	_, err = s.db.Exec(`UPDATE messages SET reactions_json = ? WHERE id = ?`, string(reactionsBytes), msgID)
	if err != nil {
		return nil, err
	}

	return &msg, nil
}

// SavePoll creates a new poll in SQLite
func (s *Storage) SavePoll(poll *protocol.Poll) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	optionsBytes, err := json.Marshal(poll.Options)
	if err != nil {
		return err
	}

	query := `INSERT OR REPLACE INTO polls (id, creator, channel, question, options_json, created_at) 
	          VALUES (?, ?, ?, ?, ?, ?)`
	_, err = s.db.Exec(query, poll.ID, poll.Creator, poll.Channel, poll.Question, string(optionsBytes), poll.CreatedAt)
	return err
}

// VotePoll registers a vote on a poll
func (s *Storage) VotePoll(pollID string, optionID int, username string) (*protocol.Poll, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var creator, channel, question, optionsJSON string
	var createdAt time.Time

	query := `SELECT creator, channel, question, options_json, created_at FROM polls WHERE id = ?`
	if err := s.db.QueryRow(query, pollID).Scan(&creator, &channel, &question, &optionsJSON, &createdAt); err != nil {
		return nil, fmt.Errorf("poll not found: %w", err)
	}

	var options []protocol.PollOption
	if err := json.Unmarshal([]byte(optionsJSON), &options); err != nil {
		return nil, err
	}

	// Remove previous vote by this user if any, and add new vote
	for i := range options {
		var newVotes []string
		for _, v := range options[i].Votes {
			if v != username {
				newVotes = append(newVotes, v)
			}
		}
		if options[i].ID == optionID {
			newVotes = append(newVotes, username)
		}
		options[i].Votes = newVotes
	}

	updatedBytes, _ := json.Marshal(options)
	_, err := s.db.Exec(`UPDATE polls SET options_json = ? WHERE id = ?`, string(updatedBytes), pollID)
	if err != nil {
		return nil, err
	}

	poll := &protocol.Poll{
		ID:        pollID,
		Creator:   creator,
		Channel:   channel,
		Question:  question,
		Options:   options,
		CreatedAt: createdAt,
	}

	// Update associated message if exists
	pollBytes, _ := json.Marshal(poll)
	_, _ = s.db.Exec(`UPDATE messages SET poll_json = ? WHERE id = ?`, string(pollBytes), pollID)

	return poll, nil
}

// SaveFile saves a shared file attachment
func (s *Storage) SaveFile(file *protocol.FileAttachment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	query := `INSERT OR REPLACE INTO files (id, filename, size, content, language, created_at) 
	          VALUES (?, ?, ?, ?, ?, ?)`
	_, err := s.db.Exec(query, file.ID, file.Filename, file.Size, file.Content, file.Language, time.Now())
	return err
}

// GetFile retrieves a shared file attachment by ID
func (s *Storage) GetFile(fileID string) (*protocol.FileAttachment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var file protocol.FileAttachment
	query := `SELECT id, filename, size, content, language FROM files WHERE id = ?`
	err := s.db.QueryRow(query, fileID).Scan(&file.ID, &file.Filename, &file.Size, &file.Content, &file.Language)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// GetChannels fetches all registered channels
func (s *Storage) GetChannels() ([]protocol.Channel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`SELECT name, topic, password_hash FROM channels ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []protocol.Channel
	for rows.Next() {
		var ch protocol.Channel
		var passHash string
		if err := rows.Scan(&ch.Name, &ch.Topic, &passHash); err != nil {
			return nil, err
		}
		ch.IsProtected = (passHash != "")
		channels = append(channels, ch)
	}
	return channels, nil
}

// CreateChannel registers a channel
func (s *Storage) CreateChannel(name, topic, passwordHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !strings.HasPrefix(name, "#") {
		name = "#" + name
	}

	if topic == "" {
		topic = fmt.Sprintf("Welcome to %s!", name)
	}

	_, err := s.db.Exec(`INSERT INTO channels (name, topic, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		name, topic, passwordHash, time.Now())
	return err
}

// GetChannelPasswordHash retrieves the password hash for a channel
func (s *Storage) GetChannelPasswordHash(name string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var hash string
	err := s.db.QueryRow(`SELECT password_hash FROM channels WHERE name = ?`, name).Scan(&hash)
	return hash, err
}

// ChannelExists checks if a channel exists
func (s *Storage) ChannelExists(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM channels WHERE name = ?)`
	_ = s.db.QueryRow(query, name).Scan(&exists)
	return exists
}

// Close closes the database connection
func (s *Storage) Close() error {
	return s.db.Close()
}
