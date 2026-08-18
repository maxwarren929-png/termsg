package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"termchat/pkg/server"
	"termchat/pkg/ui"
)

const version = "1.2.0"

func printHelp() {
	fmt.Printf(`TermChat - Real-Time Terminal Messaging Client, Server & SSH Daemon (v%s)

Usage:
  termchat                         Start the interactive TUI client
  termchat connect <host:port>     Connect to a specific server directly
  termchat server [options]        Start TermChat TCP + SSH server
  termchat serve [options]         Alias for server

Server Options:
  --port <port>                    TCP Port to listen on (default: 7777)
  --ssh-port <port>                SSH Port for zero-install clients (default: 2222, 0 to disable)
  --host <host>                    Host to bind (default: 0.0.0.0)
  --db <path>                      SQLite database path (default: termchat.db)

Client Options:
  -u, --user <name>                Set default nickname
  -s, --server <host:port>         Set default server address

Zero-Install SSH Access:
  Friends can connect instantly with zero software installed:
  $ ssh <username>@<your-ip> -p 2222

Examples:
  # Start TCP server on 7777 and SSH server on 2222
  termchat server --port 7777 --ssh-port 2222

  # Connect directly as Alice
  termchat connect 127.0.0.1:7777 -u alice

  # Launch the interactive client UI
  termchat
`, version)
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "server", "serve":
			runServer(os.Args[2:])
			return
		case "connect":
			runConnect(os.Args[2:])
			return
		case "help", "--help", "-h":
			printHelp()
			return
		case "version", "--version", "-v":
			fmt.Printf("TermChat v%s\n", version)
			return
		}
	}

	// Default: Run interactive client UI
	runClient("", "")
}

func runServer(args []string) {
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	host := fs.String("host", "0.0.0.0", "Host to bind")
	port := fs.Int("port", 7777, "TCP Port to listen on")
	sshPort := fs.Int("ssh-port", 2222, "SSH Port for zero-install clients")
	dbPath := fs.String("db", "termchat.db", "SQLite database file path")

	_ = fs.Parse(args)

	tcpAddr := fmt.Sprintf("%s:%d", *host, *port)
	srv, err := server.NewServer(tcpAddr, *dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing server: %v\n", err)
		os.Exit(1)
	}

	var sshSrv *server.SSHServer
	if *sshPort > 0 {
		sshAddr := fmt.Sprintf("%s:%d", *host, *sshPort)
		// For internal loopback, use 127.0.0.1:port
		localTCP := fmt.Sprintf("127.0.0.1:%d", *port)
		sshSrv = server.NewSSHServer(sshAddr, localTCP, "")
		go func() {
			if err := sshSrv.Start(); err != nil {
				fmt.Fprintf(os.Stderr, "SSH Server notice: %v\n", err)
			}
		}()
	}

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nShutting down TermChat servers...")
		if sshSrv != nil {
			_ = sshSrv.Stop()
		}
		_ = srv.Stop()
		os.Exit(0)
	}()

	fmt.Printf("TermChat TCP Server: %s (DB: %s)\n", tcpAddr, *dbPath)
	if *sshPort > 0 {
		fmt.Printf("TermChat SSH Daemon: %s:%d (Join via: ssh <name>@<ip> -p %d)\n", *host, *sshPort, *sshPort)
	}
	fmt.Println("Press Ctrl+C to stop.")

	if err := srv.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func runConnect(args []string) {
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	var username string
	fs.StringVar(&username, "u", "", "Nickname")
	fs.StringVar(&username, "user", "", "Nickname")

	serverAddr := "127.0.0.1:7777"
	if len(args) > 0 && args[0][0] != '-' {
		serverAddr = args[0]
		args = args[1:]
	}

	_ = fs.Parse(args)
	runClient(serverAddr, username)
}

func runClient(defaultServer, defaultNick string) {
	m := ui.NewModel(defaultServer, defaultNick)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TermChat: %v\n", err)
		os.Exit(1)
	}
}
