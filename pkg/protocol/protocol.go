package protocol

import (
	"encoding/json"
	"time"
)

// Packet Types
const (
	TypeAuth        = "AUTH"
	TypeAuthSuccess = "AUTH_SUCCESS"
	TypeAuthError   = "AUTH_ERROR"

	TypeMessage    = "MESSAGE"
	TypeReqHistory = "REQ_HISTORY"
	TypeHistory    = "HISTORY"

	TypeJoinChannel   = "JOIN_CHANNEL"
	TypeLeaveChannel  = "LEAVE_CHANNEL"
	TypeCreateChannel = "CREATE_CHANNEL"
	TypeUnlockChannel = "UNLOCK_CHANNEL"
	TypeChannelList   = "CHANNEL_LIST"

	TypeUserList   = "USER_LIST"
	TypeUserJoined = "USER_JOINED"
	TypeUserLeft   = "USER_LEFT"
	TypeUserStatus = "USER_STATUS"
	TypeNickChange = "NICK_CHANGE"

	TypeTyping    = "TYPING"
	TypeSystem    = "SYSTEM"
	TypePing      = "PING"
	TypePong      = "PONG"

	TypePoll      = "POLL"
	TypeVote      = "VOTE"
	TypeReaction  = "REACTION"
	TypeFileShare = "FILE_SHARE"
)

// User represents a connected client
type User struct {
	Username  string    `json:"username"`
	Status    string    `json:"status"` // "online", "away", "busy"
	StatusMsg string    `json:"status_msg"`
	JoinedAt  time.Time `json:"joined_at"`
}

// Channel represents a chat room
type Channel struct {
	Name        string `json:"name"`        // e.g. "#general"
	Topic       string `json:"topic"`       // e.g. "Welcome to general chat"
	IsProtected bool   `json:"is_protected"` // Protected with password
	UnreadCount int    `json:"unread_count"`
}

// PollOption represents a selectable option in a poll
type PollOption struct {
	ID    int      `json:"id"`
	Text  string   `json:"text"`
	Votes []string `json:"votes"` // usernames
}

// Poll represents a live channel poll
type Poll struct {
	ID        string       `json:"id"`
	Creator   string       `json:"creator"`
	Channel   string       `json:"channel"`
	Question  string       `json:"question"`
	Options   []PollOption `json:"options"`
	CreatedAt time.Time    `json:"created_at"`
}

// Message represents a chat message
type Message struct {
	ID          string            `json:"id"`
	Sender      string            `json:"sender"`
	Target      string            `json:"target"` // "#general" or "@alice"
	Content     string            `json:"content"`
	Timestamp   time.Time         `json:"timestamp"`
	IsDM        bool              `json:"is_dm"`
	IsSystem    bool              `json:"is_system"`
	IsEncrypted bool              `json:"is_encrypted"`
	Poll        *Poll             `json:"poll,omitempty"`
	File        *FileAttachment   `json:"file,omitempty"`
	Reactions   map[string][]string `json:"reactions,omitempty"` // emoji -> []usernames
}

// FileAttachment represents a shared snippet or file
type FileAttachment struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Content  string `json:"content"` // Base64 or plain code text
	Language string `json:"language,omitempty"`
}

// Packet is the wire protocol frame sent between client and server as a JSON line
type Packet struct {
	Type        string          `json:"type"`
	Sender      string          `json:"sender,omitempty"`
	Target      string          `json:"target,omitempty"`
	Content     string          `json:"content,omitempty"`
	Timestamp   time.Time       `json:"timestamp,omitempty"`
	ID          string          `json:"id,omitempty"`
	IsSystem    bool            `json:"is_system,omitempty"`
	IsEncrypted bool            `json:"is_encrypted,omitempty"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}

// AuthPayload payload sent during authentication
type AuthPayload struct {
	Username  string `json:"username"`
	StatusMsg string `json:"status_msg,omitempty"`
}

// AuthSuccessPayload server welcome payload
type AuthSuccessPayload struct {
	User     User      `json:"user"`
	Channels []Channel `json:"channels"`
	Users    []User    `json:"users"`
}

// HistoryPayload message history payload
type HistoryPayload struct {
	Target   string    `json:"target"`
	Messages []Message `json:"messages"`
}

// TypingPayload typing indicator payload
type TypingPayload struct {
	Username string `json:"username"`
	Target   string `json:"target"`
	IsTyping bool   `json:"is_typing"`
}

// VotePayload voting in a poll
type VotePayload struct {
	PollID   string `json:"poll_id"`
	OptionID int    `json:"option_id"`
	Username string `json:"username"`
}

// ReactionPayload adding/removing an emoji reaction
type ReactionPayload struct {
	MessageID string `json:"message_id"`
	Target    string `json:"target"`
	Emoji     string `json:"emoji"`
	Username  string `json:"username"`
}

// CreateChannelPayload for password-protected rooms
type CreateChannelPayload struct {
	Name     string `json:"name"`
	Topic    string `json:"topic"`
	Password string `json:"password,omitempty"`
}

// UnlockChannelPayload for joining protected rooms
type UnlockChannelPayload struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}
