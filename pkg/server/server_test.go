package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"termchat/pkg/client"
	"termchat/pkg/protocol"
)

func TestServerClientIntegration(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "termchat-srv-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "server_test.db")
	srvAddr := "127.0.0.1:19999"

	srv, err := NewServer(srvAddr, dbPath)
	if err != nil {
		t.Fatalf("failed to create server: %v", err)
	}

	go func() {
		_ = srv.Start()
	}()
	defer srv.Stop()

	// Wait for server to bind
	time.Sleep(100 * time.Millisecond)

	// Connect Client 1 (Alice)
	clientAlice, err := client.Connect(srvAddr, "alice", "Testing client 1")
	if err != nil {
		t.Fatalf("Alice failed to connect: %v", err)
	}
	defer clientAlice.Close()

	if len(clientAlice.InitialChannels) == 0 {
		t.Errorf("Alice received 0 initial channels")
	}

	// Connect Client 2 (Bob)
	clientBob, err := client.Connect(srvAddr, "bob", "Testing client 2")
	if err != nil {
		t.Fatalf("Bob failed to connect: %v", err)
	}
	defer clientBob.Close()

	// Wait for join announcements
	time.Sleep(100 * time.Millisecond)

	// Test Sending Channel Message from Alice to #general
	testMsg := "Hello everyone from Alice!"
	if err := clientAlice.SendMessage("#general", testMsg); err != nil {
		t.Fatalf("Alice failed to send message: %v", err)
	}

	// Bob should receive Alice's message
	var bobReceivedMsg bool
	timeout := time.After(2 * time.Second)
	for !bobReceivedMsg {
		select {
		case pkt := <-clientBob.Packets():
			if pkt.Type == protocol.TypeMessage && pkt.Sender == "alice" && pkt.Content == testMsg {
				bobReceivedMsg = true
			}
		case <-timeout:
			t.Fatalf("Bob timed out waiting for Alice's message")
		}
	}

	// Test Direct Message from Bob to Alice
	dmMsg := "Hey Alice, this is private"
	if err := clientBob.SendMessage("@alice", dmMsg); err != nil {
		t.Fatalf("Bob failed to send DM: %v", err)
	}

	var aliceReceivedDM bool
	timeout = time.After(2 * time.Second)
	for !aliceReceivedDM {
		select {
		case pkt := <-clientAlice.Packets():
			if pkt.Type == protocol.TypeMessage && pkt.Sender == "bob" && pkt.Content == dmMsg {
				aliceReceivedDM = true
			}
		case <-timeout:
			t.Fatalf("Alice timed out waiting for Bob's DM")
		}
	}

	// Test Protected Channel Creation & Unlocking
	if err := clientAlice.CreateChannel("#classified", "Top Secret", "supersecret"); err != nil {
		t.Fatalf("Failed to create protected channel: %v", err)
	}

	time.Sleep(100 * time.Millisecond)
	if !srv.storage.ChannelExists("#classified") {
		t.Errorf("expected channel #classified to exist in storage")
	}

	// Bob unlocks #classified
	if err := clientBob.UnlockChannel("#classified", "supersecret"); err != nil {
		t.Fatalf("Bob failed to unlock channel: %v", err)
	}

	// Test Poll Creation by Alice
	if err := clientAlice.CreatePoll("#general", "Best language?", []string{"Go", "Rust"}); err != nil {
		t.Fatalf("Alice failed to create poll: %v", err)
	}

	time.Sleep(100 * time.Millisecond)
}
