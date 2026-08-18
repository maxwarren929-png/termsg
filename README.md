# TermChat

> A modern, real-time, terminal-based messaging application built with **Go**, **Bubble Tea**, **Lip Gloss**, **SQLite**, and **SSH Server Support**.

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)
![SSH](https://img.shields.io/badge/SSH-Zero--Install%20Daemon-10B981?style=flat)
![Security](https://img.shields.io/badge/Security-AES--256--GCM%20E2EE-EC4899?style=flat)
![Storage](https://img.shields.io/badge/Storage-SQLite-003B57?style=flat&logo=sqlite)
![Themes](https://img.shields.io/badge/Themes-10%20Curated%20Styles-7D56F4?style=flat)

---

## Features

- **Theme Engine & Live Settings (`Ctrl+T`)**: 10 curated color themes (Tokyo Night, Catppuccin, Nord, Gruvbox, Dracula, Matrix, Monokai Pro, Rosé Pine, Solarized, and Monochrome) with live interactive preview and persistent settings.
- **Zero-Install SSH Access**: Friends can join your chat server without installing any software via `ssh <user>@<ip> -p 2222`.
- **Interactive Channel Polls**: Create live voting polls with real-time ASCII progress bars (`/poll "Question" "Option 1" "Option 2"`).
- **Message Reactions**: React to any message with clean tags (`/react 1 +1` or `/r 1 like`).
- **Code Snippet & File Sharing**: Share local files and multi-line snippets with syntax styling (`/share <filepath>`, `/save <id>`).
- **End-to-End Encrypted DMs (E2EE)**: Client-side AES-256-GCM message encryption (`/secret <passphrase>`, `/e2ee <@user> <msg>`).
- **Password-Protected Channels**: Create private locked chatrooms (`/create #secret pass123`, `/unlock #secret pass123`).
- **Multi-Channel Chatrooms & DMs**: Public rooms (`#general`, `#dev`, `#random`) and private 1-on-1 conversations (`@username`).
- **Live Presence & Typing Indicators**: Real-time statuses (`online`, `away`, `busy`), custom messages, and typing notices.
- **Quick Switcher / Command Palette (`Ctrl+K`)**: Instant search across all channels and online users.
- **Persistent SQLite Storage**: Server-backed SQLite database with automatic history sync.

---

## 🎨 Themes Included

Press **`Ctrl+T`** (or type `/theme`) anywhere in the app to open the interactive theme selector with live preview:

| Theme | Style & Character |
|---|---|
| **Tokyo Night** | Neon Cyberpunk indigo, electric cyan, and magenta |
| **Catppuccin Mocha** | Cozy pastel lavender, peach, and sapphire |
| **Nordic Frost** | Icy arctic blue, glacial frost, and clean snow |
| **Gruvbox Dark** | Retro warm amber, terracotta, and earthy tones |
| **Dracula** | High-contrast vampire purple, cyan, and hot pink |
| **Matrix Cyberpunk** | Deep hacker phosphor green and terminal emerald |
| **Monokai Pro** | Crisp spectrum palette with vivid yellow, pink, and teal |
| **Rosé Pine** | Alluring dusky pine, muted rosé, and gold |
| **Solarized Dark** | Precision lab teal, blue, and rich yellow |
| **Midnight Monochrome** | Ultra-minimalist pure grayscale and bright white accents |

---

## Interface Preview

```text
┌─ TERMCHAT ● Online ─────────────┬─ #general | Welcome to general chat ──────────────────────────┬─ ONLINE USERS (2) ──────┐
│                                 │                                                               │                         │
│ CHANNELS                        │ [1] 14:02  * alice joined the server.                         │  ● alice (You)          │
│ ▶ #general                      │ [2] 14:03  [alice]: What is your favorite terminal tool?     │    Vibing in terminal   │
│   #dev                          │     [POLL] (ID: 4f82a1b9) • 4 total votes                     │  ● bob                  │
│   * #classified                 │        [1]* Bubble Tea      ████████████░░░░  75% (3)         │    Hacking on TUI       │
│                                 │        [2]  Ratatui         ████░░░░░░░░░░░░  25% (1)         │                         │
│ DIRECT MESSAGES                 │        Vote with: /vote 4f82a1b9 <option_number>              │                         │
│   ● bob                         │     [+1 3] [like 2]                                           │                         │
│                                 │                                                               │                         │
│ ──────────────────────────────  │ [3] 14:05  [bob]: [E2EE] Hey Alice, secret message!           │                         │
│ @alice                          │ ───────────────────────────────────────────────────────────── │                         │
│ Ctrl+K: Jump | Ctrl+T: Themes   │ > Message #general (type /help for commands)...               │                         │
└─────────────────────────────────┴───────────────────────────────────────────────────────────────┴─────────────────────────┘
```

---

## Quick Start

### 1. Build the Binary

```bash
cd /home/ko/projects/termchat
go build -o termchat .
```

### 2. Start the Server (TCP + Zero-Install SSH Daemon)

```bash
./termchat server --port 7777 --ssh-port 2222
```

### 3. Connect as a Client

#### Option A: Zero-Install SSH (Friends need no software installed!)
```bash
ssh alice@your-server-ip -p 2222
```

#### Option B: Standalone TUI Client
```bash
./termchat
# Or directly connect:
./termchat connect 127.0.0.1:7777 -u alice
```

---

## Keybindings

| Shortcut | Description |
|---|---|
| `Ctrl+T` | Open **Settings & Theme Selector** with live preview |
| `Ctrl+K` | Open **Quick Switcher** / Command palette to search channels & users |
| `Tab` / `Shift+Tab` | Cycle focus between **Channels**, **Chat Viewport**, **User List**, and **Message Input** |
| `Ctrl+U` | Toggle **Online Users Sidebar** on / off |
| `↑` / `↓` | Navigate items in focused list or scroll message viewport |
| `PgUp` / `PgDn` | Fast scroll message history |
| `Enter` | Send message / select highlighted channel or user |
| `Esc` | Return focus to message input / close modal |
| `Ctrl+C` | Quit TermChat |

---

## Slash Commands

Type these directly into the message input box:

### Themes & Settings
- `/theme` or `/settings` - Open the interactive Settings & Theme Selector modal
- `/theme <name>` - Directly switch theme (e.g. `/theme nord`, `/theme catppuccin`, `/theme matrix`)

### Polls & Reactions
- `/poll "Question" "Option 1" "Option 2" ...` - Create an interactive channel poll
- `/vote <poll_id> <option_number>` - Cast a vote in a poll
- `/react <message_number> <tag>` or `/r 1 +1` - React with tags (`+1`, `heart`, `fire`, `like`)

### File Sharing & Code Snippets
- `/share <filepath>` - Share a local file or code snippet with the channel
- `/save <file_id> [output_path]` - Download and save a shared file locally

### Security & Password Protection
- `/create <#channel> [password] [topic]` - Create a public or password-protected room
- `/unlock <#channel> <password>` - Unlock a password-protected room
- `/secret <passphrase>` - Set local E2EE passphrase for automatic decryption
- `/e2ee <@user> <message>` - Send an end-to-end encrypted direct message

### General Commands
- `/join <#channel>` or `/j` - Switch/join a channel
- `/dm <@user> [msg]` or `/msg` - Open or send a private direct message
- `/nick <new_name>` - Change your nickname across the server
- `/status <online|away|busy> [msg]` - Update presence status and message
- `/users` - Toggle user sidebar visibility
- `/clear` - Clear local message feed
- `/help` - Show command help
- `/quit` - Exit TermChat
