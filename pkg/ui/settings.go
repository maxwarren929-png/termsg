package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SettingsModel struct {
	selectedIdx int
	initialID   string
	Active      bool
	width       int
	height      int
}

func NewSettingsModel() SettingsModel {
	settings := LoadSettings()
	initialIdx := 0
	for i, t := range AvailableThemes {
		if t.ID == settings.ThemeID {
			initialIdx = i
			break
		}
	}

	return SettingsModel{
		selectedIdx: initialIdx,
		initialID:   settings.ThemeID,
		Active:      false,
	}
}

func (m *SettingsModel) Open() {
	m.Active = true
	settings := LoadSettings()
	for i, t := range AvailableThemes {
		if t.ID == settings.ThemeID {
			m.selectedIdx = i
			m.initialID = t.ID
			break
		}
	}
}

func (m SettingsModel) Update(msg tea.Msg) (SettingsModel, tea.Cmd, bool) {
	if !m.Active {
		return m, nil, false
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "ctrl+c":
			// Revert to initial theme if cancelled
			ApplyTheme(m.initialID)
			m.Active = false
			return m, nil, true

		case "up", "k", "ctrl+p":
			m.selectedIdx--
			if m.selectedIdx < 0 {
				m.selectedIdx = len(AvailableThemes) - 1
			}
			// Live preview theme
			ApplyTheme(AvailableThemes[m.selectedIdx].ID)
			return m, nil, false

		case "down", "j", "ctrl+n":
			m.selectedIdx++
			if m.selectedIdx >= len(AvailableThemes) {
				m.selectedIdx = 0
			}
			// Live preview theme
			ApplyTheme(AvailableThemes[m.selectedIdx].ID)
			return m, nil, false

		case "enter":
			chosen := AvailableThemes[m.selectedIdx]
			ApplyTheme(chosen.ID)
			_ = SaveSettings(UserSettings{ThemeID: chosen.ID})
			m.initialID = chosen.ID
			m.Active = false
			return m, nil, true
		}
	}

	return m, nil, false
}

func (m SettingsModel) View(screenWidth, screenHeight int) string {
	if !m.Active {
		return ""
	}

	modalWidth := 74
	if screenWidth < 80 {
		modalWidth = screenWidth - 6
	}

	title := TitleStyle.Render("SETTINGS: THEME SELECTOR")
	sub := HelpDescStyle.Render("Select a theme to customize your terminal look & feel")

	current := AvailableThemes[m.selectedIdx]

	// 1. Left List: Themes
	var listBuilder strings.Builder
	listBuilder.WriteString(SectionHeaderStyle.Render("AVAILABLE THEMES") + "\n\n")

	for i, t := range AvailableThemes {
		activeMark := "  "
		if t.ID == CurrentTheme.ID {
			activeMark = "* "
		}

		if i == m.selectedIdx {
			item := lipgloss.NewStyle().
				Bold(true).
				Foreground(TextColor).
				Background(PrimaryColor).
				Padding(0, 1).
				Width(24).
				Render(fmt.Sprintf("› %s%s", activeMark, t.Name))
			listBuilder.WriteString(item + "\n")
		} else {
			item := lipgloss.NewStyle().
				Foreground(TextColor).
				Padding(0, 1).
				Width(24).
				Render(fmt.Sprintf("  %s%s", activeMark, t.Name))
			listBuilder.WriteString(item + "\n")
		}
	}

	themeListCol := lipgloss.NewStyle().
		Width(26).
		Render(listBuilder.String())

	// 2. Right Panel: Theme Preview
	var prevBuilder strings.Builder
	prevBuilder.WriteString(SectionHeaderStyle.Render("LIVE PREVIEW") + "\n\n")

	// Theme Name & description
	prevBuilder.WriteString(lipgloss.NewStyle().Bold(true).Foreground(current.Primary).Render(current.Name) + "\n")
	prevBuilder.WriteString(lipgloss.NewStyle().Foreground(current.TextDim).Italic(true).Render(current.Description) + "\n\n")

	// Color Swatches
	swatchStyle := func(c lipgloss.Color) string {
		return lipgloss.NewStyle().Foreground(c).Render("███")
	}

	swatches := fmt.Sprintf("Colors: %s %s %s %s %s %s\n",
		swatchStyle(current.Primary),
		swatchStyle(current.Secondary),
		swatchStyle(current.Accent),
		swatchStyle(current.Success),
		swatchStyle(current.Warning),
		swatchStyle(current.Danger),
	)
	prevBuilder.WriteString(swatches + "\n")

	// Live Chat Mockup Box
	var chatMock strings.Builder
	ts := lipgloss.NewStyle().Foreground(current.Muted).Render("14:02")
	u1 := lipgloss.NewStyle().Bold(true).Foreground(current.Secondary).Render("alice")
	u2 := lipgloss.NewStyle().Bold(true).Foreground(current.Primary).Render("you")

	chatMock.WriteString(fmt.Sprintf(" %s %s: Welcome to %s!\n", ts, u1, lipgloss.NewStyle().Bold(true).Foreground(current.Secondary).Render("#general")))
	chatMock.WriteString(fmt.Sprintf(" %s %s: Testing %s palette\n", ts, u2, lipgloss.NewStyle().Bold(true).Foreground(current.Accent).Render(current.Name)))

	badge := lipgloss.NewStyle().Bold(true).Foreground(current.Success).Background(current.HighlightBg).Padding(0, 1).Render("[E2EE]")
	chatMock.WriteString(fmt.Sprintf(" %s %s: %s Secure message\n", ts, u1, badge))

	mockBox := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(current.Primary).
		Background(current.BgCard).
		Width(38).
		Padding(0, 1).
		Render(chatMock.String())

	prevBuilder.WriteString(mockBox + "\n")

	previewCol := lipgloss.NewStyle().
		Width(42).
		PaddingLeft(2).
		Render(prevBuilder.String())

	// Join Columns
	cols := lipgloss.JoinHorizontal(lipgloss.Top, themeListCol, previewCol)

	footer := "\n" + HelpDescStyle.Render("[↑/↓ or j/k] Preview   •   [Enter] Save & Apply   •   [Esc] Cancel")

	content := lipgloss.JoinVertical(lipgloss.Left, title, sub, "\n", cols, footer)

	modal := lipgloss.NewStyle().
		BorderStyle(lipgloss.DoubleBorder()).
		BorderForeground(SecondaryColor).
		Background(BgDark).
		Width(modalWidth).
		Padding(1, 2).
		Render(content)

	return lipgloss.Place(screenWidth, screenHeight, lipgloss.Center, lipgloss.Center, modal)
}
