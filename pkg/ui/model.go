package ui

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"termchat/pkg/client"
	"termchat/pkg/protocol"
)

type ScreenState int

const (
	ScreenConnect ScreenState = iota
	ScreenChat
)

type packetMsg protocol.Packet
type errorMsg error
type connectSuccessMsg struct {
	client *client.Client
}
type clearTypingMsg struct {
	username string
}

type Model struct {
	state         ScreenState
	connectModel  ConnectModel
	chatModel     ChatModel
	settingsModel SettingsModel
	client        *client.Client
	width         int
	height        int
	quitting      bool
}

func NewModel(defaultServer string, defaultNick string) Model {
	savedSettings := LoadSettings()
	ApplyTheme(savedSettings.ThemeID)

	return Model{
		state:         ScreenConnect,
		connectModel:  NewConnectModel(defaultServer, defaultNick),
		settingsModel: NewSettingsModel(),
	}
}

func NewModelWithClient(c *client.Client, width, height int) Model {
	savedSettings := LoadSettings()
	ApplyTheme(savedSettings.ThemeID)

	cm := NewChatModel(c)
	cm.SetSize(width, height)
	return Model{
		state:         ScreenChat,
		chatModel:     cm,
		settingsModel: NewSettingsModel(),
		client:        c,
		width:         width,
		height:        height,
	}
}

func (m Model) Init() tea.Cmd {
	if m.state == ScreenChat && m.client != nil {
		_ = m.client.RequestHistory("#general")
		return waitForPacket(m.client)
	}
	return m.connectModel.Init()
}

func waitForPacket(c *client.Client) tea.Cmd {
	return func() tea.Msg {
		select {
		case pkt, ok := <-c.Packets():
			if !ok {
				return errorMsg(fmt.Errorf("connection closed"))
			}
			return packetMsg(pkt)
		case err, ok := <-c.Errors():
			if !ok {
				return errorMsg(fmt.Errorf("connection closed"))
			}
			return errorMsg(err)
		}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.connectModel.width = msg.Width
		m.connectModel.height = msg.Height
		if m.state == ScreenChat {
			m.chatModel.SetSize(msg.Width, msg.Height)
		}
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" && !m.settingsModel.Active && !m.chatModel.quickSwitch.Active {
			m.quitting = true
			if m.client != nil {
				m.client.Close()
			}
			return m, tea.Quit
		}

		if m.state == ScreenChat {
			// Check if slash command requested opening settings
			if m.chatModel.OpenSettingsRequested {
				m.chatModel.OpenSettingsRequested = false
				m.settingsModel.Open()
			}

			// If Settings modal is open, direct keys to it
			if m.settingsModel.Active {
				var cmd tea.Cmd
				var closed bool
				m.settingsModel, cmd, closed = m.settingsModel.Update(msg)
				if closed {
					m.chatModel.SetSize(m.width, m.height)
					m.chatModel.updateViewportContent()
				}
				return m, cmd
			}

			// If Quick Switcher is open, direct keys to it
			if m.chatModel.quickSwitch.Active {
				var cmd tea.Cmd
				var selectedItem *QuickSwitchItem
				m.chatModel.quickSwitch, cmd, selectedItem = m.chatModel.quickSwitch.Update(msg)
				if selectedItem != nil {
					m.chatModel.SwitchTarget(selectedItem.Label)
				}
				return m, cmd
			}

			switch msg.String() {
			case "ctrl+t":
				m.settingsModel.Open()
				return m, nil

			case "ctrl+k":
				m.chatModel.quickSwitch.Open(m.chatModel.channels, m.chatModel.users, m.client.Username())
				return m, nil

			case "ctrl+u":
				m.chatModel.showUsers = !m.chatModel.showUsers
				m.chatModel.SetSize(m.width, m.height)
				return m, nil

			case "tab":
				m.cycleFocus(true)
				return m, nil

			case "shift+tab":
				m.cycleFocus(false)
				return m, nil

			case "esc":
				m.chatModel.focus = FocusInput
				m.chatModel.input.Focus()
				return m, nil
			}

			switch m.chatModel.focus {
			case FocusChannels:
				switch msg.String() {
				case "up", "k":
					if m.chatModel.selectedChanIdx > 0 {
						m.chatModel.selectedChanIdx--
					}
					return m, nil
				case "down", "j":
					if m.chatModel.selectedChanIdx < len(m.chatModel.channels)-1 {
						m.chatModel.selectedChanIdx++
					}
					return m, nil
				case "enter":
					if len(m.chatModel.channels) > m.chatModel.selectedChanIdx {
						m.chatModel.SwitchTarget(m.chatModel.channels[m.chatModel.selectedChanIdx].Name)
						m.chatModel.focus = FocusInput
						m.chatModel.input.Focus()
					}
					return m, nil
				}

			case FocusUsers:
				switch msg.String() {
				case "up", "k":
					if m.chatModel.selectedUserIdx > 0 {
						m.chatModel.selectedUserIdx--
					}
					return m, nil
				case "down", "j":
					if m.chatModel.selectedUserIdx < len(m.chatModel.users)-1 {
						m.chatModel.selectedUserIdx++
					}
					return m, nil
				case "enter":
					if len(m.chatModel.users) > m.chatModel.selectedUserIdx {
						targetUser := "@" + m.chatModel.users[m.chatModel.selectedUserIdx].Username
						m.chatModel.SwitchTarget(targetUser)
						m.chatModel.focus = FocusInput
						m.chatModel.input.Focus()
					}
					return m, nil
				}

			case FocusMessages:
				var cmd tea.Cmd
				m.chatModel.viewport, cmd = m.chatModel.viewport.Update(msg)
				return m, cmd

			case FocusInput:
				if msg.String() == "enter" {
					cmd := m.chatModel.SendCurrentInput()
					// Check if input triggered settings
					if m.chatModel.OpenSettingsRequested {
						m.chatModel.OpenSettingsRequested = false
						m.settingsModel.Open()
					}
					return m, cmd
				}

				if time.Since(m.chatModel.lastTypingSent) > 3*time.Second && m.client != nil {
					_ = m.client.SendTyping(m.chatModel.activeTarget, true)
					m.chatModel.lastTypingSent = time.Now()
				}

				var cmd tea.Cmd
				m.chatModel.input, cmd = m.chatModel.input.Update(msg)
				return m, cmd
			}
		}

	case connectSuccessMsg:
		m.client = msg.client
		m.chatModel = NewChatModel(m.client)
		m.state = ScreenChat
		m.chatModel.SetSize(m.width, m.height)
		_ = m.client.RequestHistory("#general")
		return m, waitForPacket(m.client)

	case packetMsg:
		pkt := protocol.Packet(msg)
		m.handlePacket(pkt)
		if m.client != nil {
			return m, waitForPacket(m.client)
		}
		return m, nil

	case clearTypingMsg:
		delete(m.chatModel.typingUsers, msg.username)
		return m, nil

	case errorMsg:
		if m.state == ScreenConnect {
			m.connectModel.loading = false
			m.connectModel.err = msg.Error()
			return m, nil
		} else {
			m.chatModel.addLocalError(fmt.Sprintf("Connection error: %v", msg))
			return m, nil
		}
	}

	if m.state == ScreenConnect {
		var cmd tea.Cmd
		m.connectModel, cmd = m.connectModel.Update(msg)

		if key, ok := msg.(tea.KeyMsg); ok && key.String() == "enter" && m.connectModel.focusIdx == len(m.connectModel.inputs)-1 {
			nick := strings.TrimSpace(m.connectModel.inputs[0].Value())
			server := strings.TrimSpace(m.connectModel.inputs[1].Value())
			statusMsg := strings.TrimSpace(m.connectModel.inputs[2].Value())

			if nick == "" {
				m.connectModel.err = "Please provide a nickname"
				return m, nil
			}

			m.connectModel.loading = true
			m.connectModel.err = ""

			return m, func() tea.Msg {
				c, err := client.Connect(server, nick, statusMsg)
				if err != nil {
					return errorMsg(err)
				}
				return connectSuccessMsg{client: c}
			}
		}
		return m, cmd
	}

	return m, nil
}

func (m *Model) cycleFocus(forward bool) {
	if forward {
		switch m.chatModel.focus {
		case FocusInput:
			m.chatModel.focus = FocusChannels
			m.chatModel.input.Blur()
		case FocusChannels:
			m.chatModel.focus = FocusMessages
		case FocusMessages:
			if m.chatModel.showUsers {
				m.chatModel.focus = FocusUsers
			} else {
				m.chatModel.focus = FocusInput
				m.chatModel.input.Focus()
			}
		case FocusUsers:
			m.chatModel.focus = FocusInput
			m.chatModel.input.Focus()
		}
	} else {
		switch m.chatModel.focus {
		case FocusInput:
			if m.chatModel.showUsers {
				m.chatModel.focus = FocusUsers
				m.chatModel.input.Blur()
			} else {
				m.chatModel.focus = FocusMessages
				m.chatModel.input.Blur()
			}
		case FocusUsers:
			m.chatModel.focus = FocusMessages
		case FocusMessages:
			m.chatModel.focus = FocusChannels
		case FocusChannels:
			m.chatModel.focus = FocusInput
			m.chatModel.input.Focus()
		}
	}
}

func (m *Model) handlePacket(pkt protocol.Packet) {
	switch pkt.Type {
	case protocol.TypeMessage:
		m.chatModel.AddMessage(protocol.Message{
			ID:          pkt.ID,
			Sender:      pkt.Sender,
			Target:      pkt.Target,
			Content:     pkt.Content,
			Timestamp:   pkt.Timestamp,
			IsDM:        strings.HasPrefix(pkt.Target, "@"),
			IsSystem:    pkt.IsSystem,
			IsEncrypted: pkt.IsEncrypted,
		})

	case protocol.TypePoll:
		var poll protocol.Poll
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &poll)
			m.chatModel.UpdatePoll(poll)
		}

	case protocol.TypeReaction:
		var reactions map[string][]string
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &reactions)
			m.chatModel.UpdateReactions(pkt.ID, pkt.Target, reactions)
		}

	case protocol.TypeFileShare:
		var file protocol.FileAttachment
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &file)
			m.chatModel.AddMessage(protocol.Message{
				ID:        pkt.ID,
				Sender:    pkt.Sender,
				Target:    pkt.Target,
				Content:   pkt.Content,
				Timestamp: pkt.Timestamp,
				File:      &file,
			})
		}

	case protocol.TypeHistory:
		var hp protocol.HistoryPayload
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &hp)
			m.chatModel.SetHistory(hp.Target, hp.Messages)
		}

	case protocol.TypeChannelList:
		var channels []protocol.Channel
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &channels)
			m.chatModel.channels = channels
		}

	case protocol.TypeUserList:
		var users []protocol.User
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &users)
			m.chatModel.users = users
		}

	case protocol.TypeUserJoined:
		var user protocol.User
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &user)
			m.chatModel.users = append(m.chatModel.users, user)
		}

	case protocol.TypeUserLeft:
		var updated []protocol.User
		for _, u := range m.chatModel.users {
			if u.Username != pkt.Sender {
				updated = append(updated, u)
			}
		}
		m.chatModel.users = updated

	case protocol.TypeUserStatus:
		var user protocol.User
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &user)
			for i, u := range m.chatModel.users {
				if u.Username == user.Username {
					m.chatModel.users[i] = user
					break
				}
			}
		}

	case protocol.TypeNickChange:
		for i, u := range m.chatModel.users {
			if u.Username == pkt.Sender {
				m.chatModel.users[i].Username = pkt.Content
				break
			}
		}
		if pkt.Sender == m.client.Username() {
			m.client.SetLocalUsername(pkt.Content)
		}

	case protocol.TypeTyping:
		var tp protocol.TypingPayload
		if len(pkt.Payload) > 0 {
			_ = json.Unmarshal(pkt.Payload, &tp)
			if tp.Target == m.chatModel.activeTarget && tp.Username != m.client.Username() {
				if tp.IsTyping {
					m.chatModel.typingUsers[tp.Username] = time.Now()
				} else {
					delete(m.chatModel.typingUsers, tp.Username)
				}
			}
		}

	case protocol.TypeSystem:
		m.chatModel.AddMessage(protocol.Message{
			ID:        "sys",
			Sender:    "System",
			Target:    m.chatModel.activeTarget,
			Content:   pkt.Content,
			Timestamp: time.Now(),
			IsSystem:  true,
		})
	}
}

func (m Model) View() string {
	if m.quitting {
		return "Goodbye from TermChat!\n"
	}

	if m.state == ScreenConnect {
		return m.connectModel.View()
	}

	return m.renderChatScreen()
}

func (m Model) renderChatScreen() string {
	sidebarWidth := 26
	userListWidth := 24
	if !m.chatModel.showUsers {
		userListWidth = 0
	}

	mainWidth := m.width - sidebarWidth - userListWidth - 4
	if mainWidth < 20 {
		mainWidth = 20
	}

	sidebar := m.renderSidebar(sidebarWidth, m.height-2)
	mainChat := m.renderMainChat(mainWidth, m.height-2)

	var rightPanel string
	if m.chatModel.showUsers {
		rightPanel = m.renderUserList(userListWidth, m.height-2)
	}

	var fullView string
	if m.chatModel.showUsers {
		fullView = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, mainChat, rightPanel)
	} else {
		fullView = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, mainChat)
	}

	// Overlays: Settings modal takes top priority, then Quick Switcher
	if m.settingsModel.Active {
		return m.settingsModel.View(m.width, m.height)
	}

	if m.chatModel.quickSwitch.Active {
		return m.chatModel.quickSwitch.View(m.width, m.height)
	}

	return fullView
}

func (m Model) renderSidebar(width, height int) string {
	var b strings.Builder

	appTitle := TitleStyle.Render("TERMCHAT")
	serverBadge := lipgloss.NewStyle().Foreground(SuccessColor).Render("● Online")
	b.WriteString(fmt.Sprintf("%s %s\n", appTitle, serverBadge))
	b.WriteString(lipgloss.NewStyle().Foreground(MutedColor).Render(strings.Repeat("─", width-2)) + "\n")

	b.WriteString(SectionHeaderStyle.Render("CHANNELS") + "\n")
	for i, ch := range m.chatModel.channels {
		var itemStr string
		unread := m.chatModel.unreadCounts[ch.Name]
		badge := ""
		if unread > 0 {
			badge = " " + UnreadBadgeStyle.Render(fmt.Sprintf("%d", unread))
		}

		lockIcon := ""
		if ch.IsProtected {
			lockIcon = "* "
		}

		if ch.Name == m.chatModel.activeTarget {
			itemStr = ChannelActiveStyle.Width(width - 4).Render("▶ " + lockIcon + ch.Name + badge)
		} else if m.chatModel.focus == FocusChannels && i == m.chatModel.selectedChanIdx {
			itemStr = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor).PaddingLeft(1).Render("› " + lockIcon + ch.Name + badge)
		} else {
			itemStr = ChannelItemStyle.Render("  " + lockIcon + ch.Name + badge)
		}
		b.WriteString(itemStr + "\n")
	}

	b.WriteString("\n" + SectionHeaderStyle.Render("DIRECT MESSAGES") + "\n")
	hasDMs := false
	for _, u := range m.chatModel.users {
		if u.Username != m.client.Username() {
			hasDMs = true
			handle := "@" + u.Username
			unread := m.chatModel.unreadCounts[handle]
			badge := ""
			if unread > 0 {
				badge = " " + UnreadBadgeStyle.Render(fmt.Sprintf("%d", unread))
			}

			statusDot := StatusOnline.Render()
			if u.Status == "away" {
				statusDot = StatusAway.Render()
			} else if u.Status == "busy" {
				statusDot = StatusBusy.Render()
			}

			if handle == m.chatModel.activeTarget {
				b.WriteString(ChannelActiveStyle.Width(width-4).Render(fmt.Sprintf("▶ %s %s%s", statusDot, u.Username, badge)) + "\n")
			} else {
				b.WriteString(ChannelItemStyle.Render(fmt.Sprintf("  %s %s%s", statusDot, u.Username, badge)) + "\n")
			}
		}
	}
	if !hasDMs {
		b.WriteString(lipgloss.NewStyle().Foreground(MutedColor).Italic(true).PaddingLeft(1).Render("No active peers") + "\n")
	}

	profile := fmt.Sprintf("\n%s\n@%s\n%s",
		lipgloss.NewStyle().Foreground(MutedColor).Render(strings.Repeat("─", width-2)),
		lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).Render(m.client.Username()),
		HelpDescStyle.Render("Ctrl+K: Jump | Ctrl+T: Themes"),
	)

	style := SidebarStyle
	if m.chatModel.focus == FocusChannels {
		style = SidebarFocusedStyle
	}

	return style.Width(width).Height(height).Render(b.String() + profile)
}

func (m Model) renderMainChat(width, height int) string {
	var b strings.Builder

	var headerTitle string
	var headerTopic string

	if strings.HasPrefix(m.chatModel.activeTarget, "#") {
		headerTitle = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor).Render(m.chatModel.activeTarget)
		for _, ch := range m.chatModel.channels {
			if ch.Name == m.chatModel.activeTarget {
				lockText := ""
				if ch.IsProtected {
					lockText = " [Protected]"
				}
				headerTopic = lipgloss.NewStyle().Foreground(TextDim).Render(fmt.Sprintf("%s | %s", lockText, ch.Topic))
				break
			}
		}
	} else {
		headerTitle = lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).Render(m.chatModel.activeTarget)
		headerTopic = lipgloss.NewStyle().Foreground(TextDim).Render(" | Private DM (Type /secret for E2EE)")
	}

	header := fmt.Sprintf("%s%s\n%s", headerTitle, headerTopic,
		lipgloss.NewStyle().Foreground(MutedColor).Render(strings.Repeat("─", width-2)))
	b.WriteString(header + "\n")

	b.WriteString(m.chatModel.viewport.View() + "\n")

	var typingText string
	if len(m.chatModel.typingUsers) > 0 {
		var names []string
		now := time.Now()
		for name, t := range m.chatModel.typingUsers {
			if now.Sub(t) < 4*time.Second {
				names = append(names, name)
			}
		}
		if len(names) == 1 {
			typingText = TypingStyle.Render(fmt.Sprintf("%s is typing...", names[0]))
		} else if len(names) > 1 {
			typingText = TypingStyle.Render(fmt.Sprintf("%s are typing...", strings.Join(names, ", ")))
		}
	}
	if typingText == "" {
		typingText = " "
	}
	b.WriteString(typingText + "\n")

	inputBorder := lipgloss.NewStyle().Foreground(MutedColor).Render(strings.Repeat("─", width-2))
	b.WriteString(inputBorder + "\n")
	b.WriteString(m.chatModel.input.View())

	style := ChatAreaStyle
	if m.chatModel.focus == FocusMessages || m.chatModel.focus == FocusInput {
		style = ChatAreaFocusedStyle
	}

	return style.Width(width).Height(height).Render(b.String())
}

func (m Model) renderUserList(width, height int) string {
	var b strings.Builder

	b.WriteString(SectionHeaderStyle.Render(fmt.Sprintf("ONLINE USERS (%d)", len(m.chatModel.users))) + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(MutedColor).Render(strings.Repeat("─", width-2)) + "\n")

	for i, u := range m.chatModel.users {
		statusDot := StatusOnline.Render()
		if u.Status == "away" {
			statusDot = StatusAway.Render()
		} else if u.Status == "busy" {
			statusDot = StatusBusy.Render()
		}

		userDisplay := u.Username
		if u.Username == m.client.Username() {
			userDisplay += " (You)"
		}

		var line string
		if m.chatModel.focus == FocusUsers && i == m.chatModel.selectedUserIdx {
			line = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor).PaddingLeft(1).Render(fmt.Sprintf("› %s %s", statusDot, userDisplay))
		} else {
			line = lipgloss.NewStyle().Foreground(TextColor).PaddingLeft(1).Render(fmt.Sprintf("  %s %s", statusDot, userDisplay))
		}

		b.WriteString(line + "\n")
		if u.StatusMsg != "" {
			b.WriteString(lipgloss.NewStyle().Foreground(TextDim).Italic(true).PaddingLeft(4).Render(u.StatusMsg) + "\n")
		}
	}

	style := UserListStyle
	if m.chatModel.focus == FocusUsers {
		style = UserListFocusedStyle
	}

	return style.Width(width).Height(height).Render(b.String())
}
