package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"termchat/pkg/client"
	"termchat/pkg/crypto"
	"termchat/pkg/protocol"
)

type FocusArea int

const (
	FocusInput FocusArea = iota
	FocusChannels
	FocusMessages
	FocusUsers
)

type ChatModel struct {
	client       *client.Client
	activeTarget string // e.g. "#general" or "@alice"

	// Channels and Users
	channels        []protocol.Channel
	users           []protocol.User
	selectedChanIdx int
	selectedUserIdx int
	unreadCounts    map[string]int // target -> unread count

	// Messages & Viewport
	messages map[string][]protocol.Message
	viewport viewport.Model
	input    textinput.Model

	// Focus & Layout
	focus     FocusArea
	showUsers bool
	width     int
	height    int

	// Typing status
	typingUsers    map[string]time.Time // username -> last typed time
	lastTypingSent time.Time

	// E2EE secret passphrase
	e2eePassphrase string

	// Settings modal request
	OpenSettingsRequested bool

	// Quick Switcher modal
	quickSwitch QuickSwitchModel
}

func NewChatModel(c *client.Client) ChatModel {
	ti := textinput.New()
	ti.Placeholder = "Message #general (type /help for commands)..."
	ti.Focus()
	ti.Prompt = "> "
	ti.PromptStyle = lipgloss.NewStyle().Foreground(PrimaryColor).Bold(true)
	ti.CharLimit = 2000

	vp := viewport.New(60, 20)

	channels := c.InitialChannels
	if len(channels) == 0 {
		channels = []protocol.Channel{
			{Name: "#general", Topic: "General chat room"},
		}
	}

	m := ChatModel{
		client:         c,
		activeTarget:   "#general",
		channels:       channels,
		users:          c.InitialUsers,
		unreadCounts:   make(map[string]int),
		messages:       make(map[string][]protocol.Message),
		viewport:       vp,
		input:          ti,
		focus:          FocusInput,
		showUsers:      true,
		typingUsers:    make(map[string]time.Time),
		quickSwitch:    NewQuickSwitchModel(),
		e2eePassphrase: "",
	}

	return m
}

func (m *ChatModel) SetSize(w, h int) {
	m.width = w
	m.height = h

	sidebarWidth := 26
	userListWidth := 24
	if !m.showUsers {
		userListWidth = 0
	}

	mainWidth := w - sidebarWidth - userListWidth - 4
	if mainWidth < 20 {
		mainWidth = 20
	}

	mainHeight := h - 7
	if mainHeight < 5 {
		mainHeight = 5
	}

	m.viewport.Width = mainWidth - 2
	m.viewport.Height = mainHeight
	m.input.Width = mainWidth - 6
	m.updateViewportContent()
}

func (m *ChatModel) SwitchTarget(newTarget string) {
	if newTarget == "" {
		return
	}
	m.activeTarget = newTarget
	delete(m.unreadCounts, newTarget)

	if strings.HasPrefix(newTarget, "#") {
		m.input.Placeholder = fmt.Sprintf("Message %s (type /help for commands)...", newTarget)
	} else {
		m.input.Placeholder = fmt.Sprintf("Direct message %s (use /e2ee for encrypted)...", newTarget)
	}

	if len(m.messages[newTarget]) == 0 {
		_ = m.client.RequestHistory(newTarget)
	}

	m.updateViewportContent()
	m.viewport.GotoBottom()
}

func (m *ChatModel) AddMessage(msg protocol.Message) {
	target := msg.Target
	if msg.IsDM && !strings.HasPrefix(target, "@") {
		target = "@" + msg.Sender
	}

	m.messages[target] = append(m.messages[target], msg)

	if target == m.activeTarget {
		m.updateViewportContent()
		m.viewport.GotoBottom()
	} else {
		m.unreadCounts[target]++
	}
}

func (m *ChatModel) UpdatePoll(poll protocol.Poll) {
	target := poll.Channel
	msgs := m.messages[target]
	for i := range msgs {
		if msgs[i].Poll != nil && msgs[i].Poll.ID == poll.ID {
			msgs[i].Poll = &poll
			break
		}
	}
	if target == m.activeTarget {
		m.updateViewportContent()
	}
}

func (m *ChatModel) UpdateReactions(msgID, target string, reactions map[string][]string) {
	msgs := m.messages[target]
	for i := range msgs {
		if msgs[i].ID == msgID {
			msgs[i].Reactions = reactions
			break
		}
	}
	if target == m.activeTarget {
		m.updateViewportContent()
	}
}

func (m *ChatModel) SetHistory(target string, msgs []protocol.Message) {
	m.messages[target] = msgs
	if target == m.activeTarget {
		m.updateViewportContent()
		m.viewport.GotoBottom()
	}
}

func (m *ChatModel) updateViewportContent() {
	msgs := m.messages[m.activeTarget]
	var b strings.Builder

	if len(msgs) == 0 {
		var welcome string
		if strings.HasPrefix(m.activeTarget, "#") {
			welcome = fmt.Sprintf("\n  Welcome to %s!\n  This is the beginning of the %s channel.\n", m.activeTarget, m.activeTarget)
		} else {
			welcome = fmt.Sprintf("\n  Private Direct Message with %s\n  Use /e2ee <msg> for End-to-End Encrypted messaging.\n", m.activeTarget)
		}
		b.WriteString(lipgloss.NewStyle().Foreground(TextDim).Italic(true).Render(welcome))
	} else {
		for i, msg := range msgs {
			b.WriteString(m.renderMessage(msg, i+1) + "\n")
		}
	}

	m.viewport.SetContent(b.String())
}

var codeInlineRegex = regexp.MustCompile("`([^`]+)`")

func (m *ChatModel) renderMessage(msg protocol.Message, index int) string {
	timeStr := TimestampStyle.Render(msg.Timestamp.Format("15:04"))

	if msg.IsSystem {
		return fmt.Sprintf(" %s  %s", timeStr, SystemMsgStyle.Render(msg.Content))
	}

	var senderStyled string
	if msg.Sender == m.client.Username() {
		senderStyled = SenderSelfStyle.Render(msg.Sender)
	} else {
		senderStyled = UserColor(msg.Sender).Render(msg.Sender)
	}

	content := msg.Content

	// Decrypt E2EE message if encrypted
	if msg.IsEncrypted {
		if m.e2eePassphrase != "" {
			key := crypto.DeriveKey(m.e2eePassphrase)
			decrypted, err := crypto.Decrypt(content, key)
			if err == nil {
				content = EncryptedBadgeStyle.Render("[E2EE]") + " " + decrypted
			} else {
				content = EncryptedLockStyle.Render("[E2EE: Invalid Passphrase]")
			}
		} else {
			content = EncryptedLockStyle.Render("[E2EE Encrypted - Type /secret <passphrase> to view]")
		}
	}

	// Format inline code
	content = codeInlineRegex.ReplaceAllStringFunc(content, func(s string) string {
		code := strings.Trim(s, "`")
		return lipgloss.NewStyle().Foreground(SecondaryColor).Background(BgCard).Padding(0, 1).Render(code)
	})

	// Format @mentions
	myHandle := "@" + m.client.Username()
	if strings.Contains(content, myHandle) {
		content = strings.ReplaceAll(content, myHandle, MentionStyle.Render(myHandle))
	}

	indexTag := lipgloss.NewStyle().Foreground(MutedColor).Faint(true).Render(fmt.Sprintf("[%d]", index))
	var out strings.Builder
	out.WriteString(fmt.Sprintf(" %s %s %s: %s", indexTag, timeStr, senderStyled, content))

	// Render File Card Attachment
	if msg.File != nil {
		out.WriteString("\n" + m.renderFileCard(msg.File))
	}

	// Render Poll Box
	if msg.Poll != nil {
		out.WriteString("\n" + m.renderPollBox(msg.Poll))
	}

	// Render Reactions row
	if len(msg.Reactions) > 0 {
		out.WriteString("\n" + m.renderReactions(msg.Reactions))
	}

	return out.String()
}

func (m *ChatModel) renderPollBox(poll *protocol.Poll) string {
	var b strings.Builder
	totalVotes := 0
	for _, opt := range poll.Options {
		totalVotes += len(opt.Votes)
	}

	header := fmt.Sprintf("[POLL] (ID: %s) • %d total votes", poll.ID[:8], totalVotes)
	b.WriteString(PollHeaderStyle.Render(header) + "\n")

	barWidth := 16
	for _, opt := range poll.Options {
		percent := 0
		if totalVotes > 0 {
			percent = int(float64(len(opt.Votes)) / float64(totalVotes) * 100)
		}
		filledLen := (percent * barWidth) / 100
		if filledLen > barWidth {
			filledLen = barWidth
		}
		emptyLen := barWidth - filledLen

		bar := PollBarFilled.Render(strings.Repeat("█", filledLen)) + PollBarEmpty.Render(strings.Repeat("░", emptyLen))
		userVoted := false
		for _, u := range opt.Votes {
			if u == m.client.Username() {
				userVoted = true
				break
			}
		}

		voteMark := " "
		if userVoted {
			voteMark = "*"
		}

		optLine := fmt.Sprintf("  [%d]%s %-16s %s %3d%% (%d)", opt.ID, voteMark, opt.Text, bar, percent, len(opt.Votes))
		b.WriteString(optLine + "\n")
	}

	b.WriteString(HelpDescStyle.Render(fmt.Sprintf("Vote with: /vote %s <option_number>", poll.ID[:8])))
	return PollBoxStyle.Render(b.String())
}

func (m *ChatModel) renderFileCard(file *protocol.FileAttachment) string {
	var b strings.Builder
	header := fmt.Sprintf("FILE: %s (%d bytes) [ID: %s]", file.Filename, file.Size, file.ID[:8])
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(AccentColor).Render(header) + "\n")

	lines := strings.Split(strings.TrimSpace(file.Content), "\n")
	maxPreview := 5
	for i, l := range lines {
		if i >= maxPreview {
			b.WriteString(lipgloss.NewStyle().Foreground(TextDim).Render(fmt.Sprintf("   ... and %d more lines\n", len(lines)-maxPreview)))
			break
		}
		b.WriteString(lipgloss.NewStyle().Foreground(TextColor).Render(fmt.Sprintf("   │ %s\n", l)))
	}

	b.WriteString(HelpDescStyle.Render(fmt.Sprintf("Save with: /save %s [path]", file.ID[:8])))
	return FileCardStyle.Render(b.String())
}

func (m *ChatModel) renderReactions(reactions map[string][]string) string {
	var b strings.Builder
	b.WriteString("      ")
	for tag, users := range reactions {
		hasMyVote := false
		for _, u := range users {
			if u == m.client.Username() {
				hasMyVote = true
				break
			}
		}

		style := ReactionChipStyle
		if hasMyVote {
			style = style.BorderForeground(PrimaryColor).Foreground(PrimaryColor).Bold(true)
		}
		b.WriteString(style.Render(fmt.Sprintf("[%s %d]", tag, len(users))) + " ")
	}
	return b.String()
}

func (m *ChatModel) SendCurrentInput() tea.Cmd {
	raw := strings.TrimSpace(m.input.Value())
	if raw == "" {
		return nil
	}
	m.input.SetValue("")

	// Handle Slash Commands
	if strings.HasPrefix(raw, "/") {
		m.handleSlashCommand(raw)
		return nil
	}

	// Normal chat message
	_ = m.client.SendMessage(m.activeTarget, raw)
	return nil
}

func (m *ChatModel) handleSlashCommand(cmdStr string) {
	parts := strings.Fields(cmdStr)
	if len(parts) == 0 {
		return
	}

	command := strings.ToLower(parts[0])

	switch command {
	case "/help", "/h", "/?":
		helpMsg := `
TermChat Commands:
  • /join, /j <#chan> [pass]     - Switch or join channel (optional password)
  • /create, /c <#chan> [pass]   - Create public or password-protected channel
  • /unlock <#chan> <password>   - Unlock a protected channel
  • /dm, /msg <@user> [message]  - Open DM or send direct message
  • /e2ee <@user> <message>      - Send End-to-End Encrypted message
  • /secret <passphrase>         - Set local E2EE decryption passphrase
  • /poll "Question" "Opt1" ...  - Create interactive channel poll
  • /vote <poll_id> <option_num> - Vote in a poll
  • /react, /r <msg_idx> <tag>   - React to message (e.g. /r 1 +1 or like)
  • /share <filepath>            - Share a local code/text file
  • /save <file_id> [path]       - Save a shared file locally
  • /nick <new_name>             - Change your nickname
  • /status <online|away|busy>   - Change status indicator
  • /theme [name]                - Open Theme Selector or switch theme (Ctrl+T)
  • /users                       - Toggle online users list sidebar
  • /clear                       - Clear messages in current view
  • /quit, /q, /exit             - Disconnect and quit
`
		m.AddMessage(protocol.Message{
			ID:        "sys",
			Sender:    "Help",
			Target:    m.activeTarget,
			Content:   helpMsg,
			Timestamp: time.Now(),
			IsSystem:  true,
		})

	case "/join", "/j":
		if len(parts) < 2 {
			m.addLocalError("Usage: /join <#channel> [password]")
			return
		}
		ch := parts[1]
		if !strings.HasPrefix(ch, "#") {
			ch = "#" + ch
		}
		if len(parts) > 2 {
			_ = m.client.UnlockChannel(ch, parts[2])
		}
		m.SwitchTarget(ch)

	case "/create", "/c":
		if len(parts) < 2 {
			m.addLocalError("Usage: /create <#channel_name> [password] [topic]")
			return
		}
		chName := parts[1]
		password := ""
		topic := ""
		if len(parts) > 2 {
			if !strings.Contains(parts[2], " ") && len(parts) > 3 {
				password = parts[2]
				topic = strings.Join(parts[3:], " ")
			} else {
				topic = strings.Join(parts[2:], " ")
			}
		}
		_ = m.client.CreateChannel(chName, topic, password)

	case "/unlock":
		if len(parts) < 3 {
			m.addLocalError("Usage: /unlock <#channel> <password>")
			return
		}
		_ = m.client.UnlockChannel(parts[1], parts[2])

	case "/poll":
		args := parseQuotedArgs(cmdStr)
		if len(args) < 3 {
			m.addLocalError("Usage: /poll \"Question\" \"Option 1\" \"Option 2\" ...")
			return
		}
		question := args[0]
		options := args[1:]
		_ = m.client.CreatePoll(m.activeTarget, question, options)

	case "/vote":
		if len(parts) < 3 {
			m.addLocalError("Usage: /vote <poll_id_or_prefix> <option_number>")
			return
		}
		pollID := parts[1]
		optNum, err := strconv.Atoi(parts[2])
		if err != nil {
			m.addLocalError("Option number must be an integer (e.g. 1, 2)")
			return
		}

		fullID := m.findPollID(pollID)
		_ = m.client.Vote(fullID, optNum)

	case "/react", "/r":
		if len(parts) < 3 {
			m.addLocalError("Usage: /react <msg_number_or_id> <tag> (e.g. /r 1 +1)")
			return
		}
		idx, err := strconv.Atoi(parts[1])
		reactionTag := parts[2]
		var targetMsgID string
		msgs := m.messages[m.activeTarget]
		if err == nil && idx >= 1 && idx <= len(msgs) {
			targetMsgID = msgs[idx-1].ID
		} else {
			targetMsgID = parts[1]
		}
		_ = m.client.React(targetMsgID, m.activeTarget, reactionTag)

	case "/share":
		if len(parts) < 2 {
			m.addLocalError("Usage: /share <filepath>")
			return
		}
		filePath := parts[1]
		data, err := os.ReadFile(filePath)
		if err != nil {
			m.addLocalError(fmt.Sprintf("Failed to read file: %v", err))
			return
		}
		filename := filepath.Base(filePath)
		ext := filepath.Ext(filename)
		_ = m.client.ShareFile(m.activeTarget, filename, string(data), ext)

	case "/save":
		if len(parts) < 2 {
			m.addLocalError("Usage: /save <file_id> [destination_path]")
			return
		}
		fileID := parts[1]
		targetFile := m.findFileByID(fileID)
		if targetFile == nil {
			m.addLocalError(fmt.Sprintf("File with ID %s not found in recent history", fileID))
			return
		}
		dest := targetFile.Filename
		if len(parts) > 2 {
			dest = parts[2]
		}
		if err := os.WriteFile(dest, []byte(targetFile.Content), 0644); err != nil {
			m.addLocalError(fmt.Sprintf("Failed to save file: %v", err))
		} else {
			m.AddMessage(protocol.Message{
				ID:        "sys",
				Sender:    "System",
				Target:    m.activeTarget,
				Content:   fmt.Sprintf("File saved successfully to **%s**", dest),
				Timestamp: time.Now(),
				IsSystem:  true,
			})
		}

	case "/secret":
		if len(parts) < 2 {
			m.e2eePassphrase = ""
			m.AddMessage(protocol.Message{
				ID:        "sys",
				Sender:    "System",
				Target:    m.activeTarget,
				Content:   "E2EE passphrase cleared.",
				Timestamp: time.Now(),
				IsSystem:  true,
			})
			m.updateViewportContent()
			return
		}
		m.e2eePassphrase = strings.Join(parts[1:], " ")
		m.AddMessage(protocol.Message{
			ID:        "sys",
			Sender:    "System",
			Target:    m.activeTarget,
			Content:   "E2EE Passphrase updated. Encrypted messages will now decrypt automatically.",
			Timestamp: time.Now(),
			IsSystem:  true,
		})
		m.updateViewportContent()

	case "/e2ee":
		if len(parts) < 3 {
			m.addLocalError("Usage: /e2ee <@username> <secret message>")
			return
		}
		targetUser := parts[1]
		if !strings.HasPrefix(targetUser, "@") {
			targetUser = "@" + targetUser
		}
		if m.e2eePassphrase == "" {
			m.addLocalError("Please set your E2EE passphrase first using: /secret <your_passphrase>")
			return
		}
		msgText := strings.Join(parts[2:], " ")
		if err := m.client.SendEncryptedMessage(targetUser, msgText, m.e2eePassphrase); err != nil {
			m.addLocalError(fmt.Sprintf("E2EE send error: %v", err))
		}

	case "/dm", "/msg":
		if len(parts) < 2 {
			m.addLocalError("Usage: /dm <@username> [message]")
			return
		}
		user := parts[1]
		if !strings.HasPrefix(user, "@") {
			user = "@" + user
		}
		m.SwitchTarget(user)
		if len(parts) > 2 {
			dmContent := strings.Join(parts[2:], " ")
			_ = m.client.SendMessage(user, dmContent)
		}

	case "/nick":
		if len(parts) < 2 {
			m.addLocalError("Usage: /nick <new_nickname>")
			return
		}
		_ = m.client.SetNickname(parts[1])

	case "/status":
		if len(parts) < 2 {
			m.addLocalError("Usage: /status <online|away|busy> [custom status message]")
			return
		}
		st := parts[1]
		customMsg := ""
		if len(parts) > 2 {
			customMsg = strings.Join(parts[2:], " ")
		}
		_ = m.client.SetStatus(st, customMsg)

	case "/theme", "/themes", "/settings":
		if len(parts) > 1 {
			themeName := strings.ToLower(parts[1])
			found := false
			for _, t := range AvailableThemes {
				if strings.ToLower(t.ID) == themeName || strings.ToLower(t.Name) == themeName {
					ApplyTheme(t.ID)
					_ = SaveSettings(UserSettings{ThemeID: t.ID})
					m.AddMessage(protocol.Message{
						ID:        "sys",
						Sender:    "System",
						Target:    m.activeTarget,
						Content:   fmt.Sprintf("Theme changed to **%s** (%s).", t.Name, t.Description),
						Timestamp: time.Now(),
						IsSystem:  true,
					})
					found = true
					break
				}
			}
			if !found {
				m.addLocalError(fmt.Sprintf("Theme '%s' not found. Type /theme or press Ctrl+T to browse all themes.", themeName))
			}
		} else {
			m.OpenSettingsRequested = true
		}

	case "/users":
		m.showUsers = !m.showUsers
		m.SetSize(m.width, m.height)

	case "/clear":
		m.messages[m.activeTarget] = nil
		m.updateViewportContent()

	case "/quit", "/q", "/exit":
		m.client.Close()

	default:
		m.addLocalError(fmt.Sprintf("Unknown command '%s'. Type /help for available commands.", command))
	}
}

func (m *ChatModel) findPollID(prefix string) string {
	msgs := m.messages[m.activeTarget]
	for _, msg := range msgs {
		if msg.Poll != nil && strings.HasPrefix(msg.Poll.ID, prefix) {
			return msg.Poll.ID
		}
	}
	return prefix
}

func (m *ChatModel) findFileByID(prefix string) *protocol.FileAttachment {
	msgs := m.messages[m.activeTarget]
	for _, msg := range msgs {
		if msg.File != nil && strings.HasPrefix(msg.File.ID, prefix) {
			return msg.File
		}
	}
	return nil
}

func (m *ChatModel) addLocalError(errText string) {
	m.AddMessage(protocol.Message{
		ID:        "err",
		Sender:    "System",
		Target:    m.activeTarget,
		Content:   fmt.Sprintf("[WARN] %s", errText),
		Timestamp: time.Now(),
		IsSystem:  true,
	})
}

func parseQuotedArgs(input string) []string {
	var args []string
	var current strings.Builder
	inQuotes := false

	fields := strings.Fields(input)
	if len(fields) <= 1 {
		return nil
	}
	cmdLen := len(fields[0])
	rest := strings.TrimSpace(input[cmdLen:])

	for i := 0; i < len(rest); i++ {
		c := rest[i]
		if c == '"' {
			inQuotes = !inQuotes
			if !inQuotes {
				args = append(args, current.String())
				current.Reset()
			}
		} else if inQuotes {
			current.WriteByte(c)
		} else if c != ' ' {
			current.WriteByte(c)
		} else if current.Len() > 0 {
			args = append(args, current.String())
			current.Reset()
		}
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args
}
