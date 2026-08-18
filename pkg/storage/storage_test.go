package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"termchat/pkg/protocol"
)

func TestStorage_ChannelsAndMessages(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "termchat-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	st, err := NewStorage(dbPath)
	if err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}
	defer st.Close()

	// Verify default channels
	channels, err := st.GetChannels()
	if err != nil {
		t.Fatalf("failed to get channels: %v", err)
	}
	if len(channels) < 4 {
		t.Errorf("expected at least 4 default channels, got %d", len(channels))
	}

	// Create custom channel
	err = st.CreateChannel("#testing", "Channel for automated tests", "")
	if err != nil {
		t.Fatalf("failed to create channel: %v", err)
	}

	if !st.ChannelExists("#testing") {
		t.Errorf("expected channel #testing to exist")
	}

	// Save and retrieve channel messages
	msg1 := protocol.Message{
		ID:        "msg-1",
		Sender:    "alice",
		Target:    "#testing",
		Content:   "Hello world",
		Timestamp: time.Now().Add(-2 * time.Minute),
	}
	msg2 := protocol.Message{
		ID:        "msg-2",
		Sender:    "bob",
		Target:    "#testing",
		Content:   "Hi Alice!",
		Timestamp: time.Now().Add(-1 * time.Minute),
	}

	if err := st.SaveMessage(msg1); err != nil {
		t.Fatalf("failed to save msg1: %v", err)
	}
	if err := st.SaveMessage(msg2); err != nil {
		t.Fatalf("failed to save msg2: %v", err)
	}

	history, err := st.GetRecentMessages("#testing", 10)
	if err != nil {
		t.Fatalf("failed to get history: %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(history))
	}
	if history[0].ID != "msg-1" || history[1].ID != "msg-2" {
		t.Errorf("messages not in chronological order: %+v", history)
	}

	// Test DM History
	dm1 := protocol.Message{
		ID:        "dm-1",
		Sender:    "alice",
		Target:    "@bob",
		Content:   "Private hello",
		Timestamp: time.Now().Add(-1 * time.Minute),
		IsDM:      true,
	}
	dm2 := protocol.Message{
		ID:        "dm-2",
		Sender:    "bob",
		Target:    "@alice",
		Content:   "Private reply",
		Timestamp: time.Now(),
		IsDM:      true,
	}

	_ = st.SaveMessage(dm1)
	_ = st.SaveMessage(dm2)

	dmHistory, err := st.GetDMHistory("alice", "bob", 10)
	if err != nil {
		t.Fatalf("failed to get DM history: %v", err)
	}
	if len(dmHistory) != 2 {
		t.Fatalf("expected 2 DM messages, got %d", len(dmHistory))
	}
	if dmHistory[0].Content != "Private hello" || dmHistory[1].Content != "Private reply" {
		t.Errorf("unexpected DM history content: %+v", dmHistory)
	}

	// Test Polls
	poll := &protocol.Poll{
		ID:       "poll-1",
		Creator:  "alice",
		Channel:  "#testing",
		Question: "Go vs Rust?",
		Options: []protocol.PollOption{
			{ID: 1, Text: "Go", Votes: []string{}},
			{ID: 2, Text: "Rust", Votes: []string{}},
		},
		CreatedAt: time.Now(),
	}
	if err := st.SavePoll(poll); err != nil {
		t.Fatalf("failed to save poll: %v", err)
	}

	updatedPoll, err := st.VotePoll("poll-1", 1, "bob")
	if err != nil {
		t.Fatalf("failed to vote in poll: %v", err)
	}
	if len(updatedPoll.Options[0].Votes) != 1 || updatedPoll.Options[0].Votes[0] != "bob" {
		t.Errorf("unexpected poll votes: %+v", updatedPoll)
	}

	// Test Reactions
	updatedMsg, err := st.AddReaction("msg-1", "+1", "bob")
	if err != nil {
		t.Fatalf("failed to add reaction: %v", err)
	}
	if len(updatedMsg.Reactions["+1"]) != 1 {
		t.Errorf("expected 1 reaction, got %+v", updatedMsg.Reactions)
	}
}
