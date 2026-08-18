package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"termchat/pkg/protocol"
)

type QuickSwitchItem struct {
	Label string
	IsDM  bool
	Desc  string
}

type QuickSwitchModel struct {
	input       textinput.Model
	allItems    []QuickSwitchItem
	filtered    []QuickSwitchItem
	selectedIdx int
	width       int
	height      int
	Active      bool
}

func NewQuickSwitchModel() QuickSwitchModel {
	ti := textinput.New()
	ti.Placeholder = "Search channel or user..."
	ti.Prompt = "Jump to: "
	ti.PromptStyle = lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	ti.Focus()

	return QuickSwitchModel{
		input:  ti,
		Active: false,
	}
}

func (m *QuickSwitchModel) Open(channels []protocol.Channel, users []protocol.User, currentNick string) {
	m.Active = true
	m.input.SetValue("")
	m.input.Focus()
	m.selectedIdx = 0

	var items []QuickSwitchItem
	for _, ch := range channels {
		items = append(items, QuickSwitchItem{
			Label: ch.Name,
			IsDM:  false,
			Desc:  ch.Topic,
		})
	}

	for _, u := range users {
		if u.Username != currentNick {
			desc := fmt.Sprintf("[%s] %s", u.Status, u.StatusMsg)
			items = append(items, QuickSwitchItem{
				Label: "@" + u.Username,
				IsDM:  true,
				Desc:  strings.TrimSpace(desc),
			})
		}
	}

	m.allItems = items
	m.filter()
}

func (m *QuickSwitchModel) filter() {
	query := strings.ToLower(strings.TrimSpace(m.input.Value()))
	if query == "" {
		m.filtered = m.allItems
	} else {
		var res []QuickSwitchItem
		for _, item := range m.allItems {
			if strings.Contains(strings.ToLower(item.Label), query) || strings.Contains(strings.ToLower(item.Desc), query) {
				res = append(res, item)
			}
		}
		m.filtered = res
	}

	if m.selectedIdx >= len(m.filtered) {
		m.selectedIdx = 0
	}
	if m.selectedIdx < 0 && len(m.filtered) > 0 {
		m.selectedIdx = 0
	}
}

func (m QuickSwitchModel) Update(msg tea.Msg) (QuickSwitchModel, tea.Cmd, *QuickSwitchItem) {
	if !m.Active {
		return m, nil, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "ctrl+c":
			m.Active = false
			return m, nil, nil

		case "up", "ctrl+p":
			if len(m.filtered) > 0 {
				m.selectedIdx--
				if m.selectedIdx < 0 {
					m.selectedIdx = len(m.filtered) - 1
				}
			}
			return m, nil, nil

		case "down", "ctrl+n":
			if len(m.filtered) > 0 {
				m.selectedIdx++
				if m.selectedIdx >= len(m.filtered) {
					m.selectedIdx = 0
				}
			}
			return m, nil, nil

		case "enter":
			if len(m.filtered) > 0 && m.selectedIdx < len(m.filtered) {
				selected := m.filtered[m.selectedIdx]
				m.Active = false
				return m, nil, &selected
			}
			m.Active = false
			return m, nil, nil
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.filter()
	return m, cmd, nil
}

func (m QuickSwitchModel) View(screenWidth, screenHeight int) string {
	if !m.Active {
		return ""
	}

	modalWidth := 60
	if screenWidth < 70 {
		modalWidth = screenWidth - 10
	}

	var content strings.Builder
	content.WriteString(m.input.View() + "\n\n")

	if len(m.filtered) == 0 {
		content.WriteString(HelpDescStyle.Render("  No channels or users found.\n"))
	} else {
		maxShow := 8
		for i, item := range m.filtered {
			if i >= maxShow {
				content.WriteString(HelpDescStyle.Render(fmt.Sprintf("  ... and %d more\n", len(m.filtered)-maxShow)))
				break
			}

			tag := "[#]"
			if item.IsDM {
				tag = "[@]"
			}
			line := fmt.Sprintf("%s %-15s %s", tag, item.Label, lipgloss.NewStyle().Foreground(TextDim).Render(item.Desc))

			if i == m.selectedIdx {
				styledLine := lipgloss.NewStyle().
					Bold(true).
					Foreground(TextColor).
					Background(PrimaryColor).
					Width(modalWidth - 4).
					Render(" > " + line)
				content.WriteString(styledLine + "\n")
			} else {
				content.WriteString("   " + line + "\n")
			}
		}
	}

	content.WriteString("\n" + HelpDescStyle.Render("[↑/↓] Navigate   •   [Enter] Switch   •   [Esc] Cancel"))

	modal := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(SecondaryColor).
		Background(BgCard).
		Width(modalWidth).
		Padding(1, 2).
		Render(content.String())

	return lipgloss.Place(screenWidth, screenHeight, lipgloss.Center, lipgloss.Center, modal)
}
