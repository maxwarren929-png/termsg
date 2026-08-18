package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ConnectModel struct {
	inputs   []textinput.Model
	focusIdx int
	err      string
	loading  bool
	width    int
	height   int
}

func NewConnectModel(defaultServer string, defaultNick string) ConnectModel {
	inputs := make([]textinput.Model, 3)

	if defaultNick == "" {
		defaultNick = os.Getenv("USER")
		if defaultNick == "" {
			defaultNick = "Gopher"
		}
	}
	if defaultServer == "" {
		defaultServer = "127.0.0.1:7777"
	}

	// 1. Username
	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Nickname (e.g. alice, neo)"
	inputs[0].SetValue(defaultNick)
	inputs[0].CharLimit = 20
	inputs[0].Width = 32
	inputs[0].Focus()
	inputs[0].Prompt = "Nickname:   "
	inputs[0].PromptStyle = lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)

	// 2. Server Address
	inputs[1] = textinput.New()
	inputs[1].Placeholder = "host:port (e.g. 127.0.0.1:7777)"
	inputs[1].SetValue(defaultServer)
	inputs[1].CharLimit = 64
	inputs[1].Width = 32
	inputs[1].Prompt = "Server:     "
	inputs[1].PromptStyle = lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)

	// 3. Status message
	inputs[2] = textinput.New()
	inputs[2].Placeholder = "Custom status (optional)"
	inputs[2].SetValue("Vibing in terminal")
	inputs[2].CharLimit = 40
	inputs[2].Width = 32
	inputs[2].Prompt = "Status:     "
	inputs[2].PromptStyle = lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)

	return ConnectModel{
		inputs:   inputs,
		focusIdx: 0,
	}
}

func (m ConnectModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m ConnectModel) Update(msg tea.Msg) (ConnectModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "up", "down":
			if msg.String() == "up" || msg.String() == "shift+tab" {
				m.focusIdx--
				if m.focusIdx < 0 {
					m.focusIdx = len(m.inputs) - 1
				}
			} else {
				m.focusIdx++
				if m.focusIdx >= len(m.inputs) {
					m.focusIdx = 0
				}
			}

			cmds := make([]tea.Cmd, len(m.inputs))
			for i := 0; i < len(m.inputs); i++ {
				if i == m.focusIdx {
					cmds[i] = m.inputs[i].Focus()
				} else {
					m.inputs[i].Blur()
				}
			}
			return m, tea.Batch(cmds...)

		case "enter":
			if m.focusIdx < len(m.inputs)-1 {
				m.focusIdx++
				cmds := make([]tea.Cmd, len(m.inputs))
				for i := 0; i < len(m.inputs); i++ {
					if i == m.focusIdx {
						cmds[i] = m.inputs[i].Focus()
					} else {
						m.inputs[i].Blur()
					}
				}
				return m, tea.Batch(cmds...)
			}
			return m, nil
		}
	}

	cmd := m.updateInputs(msg)
	return m, cmd
}

func (m *ConnectModel) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return tea.Batch(cmds...)
}

func (m ConnectModel) View() string {
	banner := `
  ╔═══════════════════════════════════════════════════════════════╗
  ║   _____                     ____  _             _             ║
  ║  |_   _|__ _ __ _ __ ___   / ___|| |__   __ _  | |_           ║
  ║    | |/ _ \ '__| '_ ` + "`" + ` _ \ | |   | '_ \ / _` + "`" + ` | | __|          ║
  ║    | |  __/ |  | | | | | | | |___| | | | (_| | | |_           ║
  ║    |_|\___|_|  |_| |_| |_|  \____|_| |_|\__,_|  \__|          ║
  ║                                                               ║
  ║         Ultra-Fast Real-Time Terminal Messaging System        ║
  ╚═══════════════════════════════════════════════════════════════╝
`
	styledBanner := BannerStyle.Render(banner)

	var form strings.Builder
	form.WriteString("\n")

	for _, input := range m.inputs {
		form.WriteString("   " + input.View() + "\n\n")
	}

	helpText := HelpDescStyle.Render("   [Tab/Arrow Keys] Navigate   •   [Enter] Next / Connect   •   [Ctrl+C] Quit\n")

	var statusText string
	if m.loading {
		statusText = BannerStyle.Render("   Connecting to server...\n")
	} else if m.err != "" {
		statusText = ErrorStyle.Render(fmt.Sprintf("   [ERROR] %s\n", m.err))
	} else {
		statusText = "\n"
	}

	cardContent := lipgloss.JoinVertical(
		lipgloss.Left,
		styledBanner,
		statusText,
		form.String(),
		helpText,
	)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(PrimaryColor).
		Padding(1, 2).
		Render(cardContent)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
