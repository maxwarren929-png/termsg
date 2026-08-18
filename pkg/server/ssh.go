package server

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
	"termchat/pkg/client"
	"termchat/pkg/ui"
)

type SSHServer struct {
	addr          string
	tcpServerAddr string
	sshServer     *ssh.Server
	hostKeyPath   string
}

func NewSSHServer(sshAddr string, tcpServerAddr string, hostKeyPath string) *SSHServer {
	return &SSHServer{
		addr:          sshAddr,
		tcpServerAddr: tcpServerAddr,
		hostKeyPath:   hostKeyPath,
	}
}

func (s *SSHServer) Start() error {
	hostSigner, err := s.getOrGenerateHostKey()
	if err != nil {
		return fmt.Errorf("failed to configure SSH host key: %w", err)
	}

	server := &ssh.Server{
		Addr: s.addr,
		Handler: func(sess ssh.Session) {
			s.handleSSHSession(sess)
		},
	}
	server.AddHostKey(hostSigner)
	s.sshServer = server

	log.Printf("TermChat SSH server listening on %s (Connect via: ssh <user>@<host> -p %s)\n", s.addr, s.addr)
	return server.ListenAndServe()
}

func (s *SSHServer) Stop() error {
	if s.sshServer != nil {
		return s.sshServer.Close()
	}
	return nil
}

func (s *SSHServer) handleSSHSession(sess ssh.Session) {
	ptyReq, winCh, isPty := sess.Pty()
	if !isPty {
		_, _ = io.WriteString(sess, "TermChat requires a PTY (terminal) connection. Run ssh with -t.\n")
		return
	}

	username := sess.User()
	if username == "" || username == "root" || username == "admin" || username == "user" {
		username = fmt.Sprintf("Gopher%d", os.Getpid()%1000)
	}

	// Connect to local TermChat backend
	cl, err := client.Connect(s.tcpServerAddr, username, "Connected via SSH")
	if err != nil {
		_, _ = io.WriteString(sess, fmt.Sprintf("Failed to connect to TermChat engine: %v\n", err))
		return
	}
	defer cl.Close()

	m := ui.NewModelWithClient(cl, ptyReq.Window.Width, ptyReq.Window.Height)
	p := tea.NewProgram(
		m,
		tea.WithInput(sess),
		tea.WithOutput(sess),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	// Listen for terminal resize events from SSH client
	go func() {
		for win := range winCh {
			p.Send(tea.WindowSizeMsg{
				Width:  win.Width,
				Height: win.Height,
			})
		}
	}()

	if _, err := p.Run(); err != nil {
		log.Printf("SSH Session error for %s: %v\n", username, err)
	}
}

func (s *SSHServer) getOrGenerateHostKey() (ssh.Signer, error) {
	if s.hostKeyPath == "" {
		home, _ := os.UserHomeDir()
		s.hostKeyPath = filepath.Join(home, ".termchat_host_key")
	}

	keyData, err := os.ReadFile(s.hostKeyPath)
	if err == nil {
		return gossh.ParsePrivateKey(keyData)
	}

	// Generate a new Ed25519 host key
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	privBytes, err := gossh.MarshalPrivateKey(priv, "")
	if err != nil {
		return nil, err
	}

	pemBlock := pem.EncodeToMemory(privBytes)
	_ = os.WriteFile(s.hostKeyPath, pemBlock, 0600)

	return gossh.ParsePrivateKey(pemBlock)
}
