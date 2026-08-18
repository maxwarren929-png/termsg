package ui

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Primary     lipgloss.Color `json:"primary"`
	Secondary   lipgloss.Color `json:"secondary"`
	Accent      lipgloss.Color `json:"accent"`
	Success     lipgloss.Color `json:"success"`
	Warning     lipgloss.Color `json:"warning"`
	Danger      lipgloss.Color `json:"danger"`
	Muted       lipgloss.Color `json:"muted"`
	BgDark      lipgloss.Color `json:"bg_dark"`
	BgCard      lipgloss.Color `json:"bg_card"`
	TextColor   lipgloss.Color `json:"text_color"`
	TextDim     lipgloss.Color `json:"text_dim"`
	HighlightBg lipgloss.Color `json:"highlight_bg"`
}

type UserSettings struct {
	ThemeID string `json:"theme_id"`
}

var AvailableThemes = []Theme{
	{
		ID:          "tokyo-night",
		Name:        "Tokyo Night",
		Description: "Neon Cyberpunk indigo, cyan, and magenta",
		Primary:     lipgloss.Color("#7AA2F7"), // Indigo/Blue
		Secondary:   lipgloss.Color("#7DCFFF"), // Cyan
		Accent:      lipgloss.Color("#BB9AF7"), // Magenta
		Success:     lipgloss.Color("#9ECE6A"), // Green
		Warning:     lipgloss.Color("#E0AF68"), // Yellow/Amber
		Danger:      lipgloss.Color("#F7768E"), // Coral Red
		Muted:       lipgloss.Color("#565F89"), // Slate Muted
		BgDark:      lipgloss.Color("#1A1B26"), // Deep Indigo Dark
		BgCard:      lipgloss.Color("#24283B"), // Card Blue-Black
		TextColor:   lipgloss.Color("#C0CAF5"), // Soft Violet White
		TextDim:     lipgloss.Color("#787C99"), // Dim
		HighlightBg: lipgloss.Color("#283457"), // Highlight
	},
	{
		ID:          "catppuccin",
		Name:        "Catppuccin Mocha",
		Description: "Cozy pastel lavender, peach, and sapphire",
		Primary:     lipgloss.Color("#CBA6F7"), // Mauve
		Secondary:   lipgloss.Color("#89B4FA"), // Blue
		Accent:      lipgloss.Color("#F5C2E7"), // Pink
		Success:     lipgloss.Color("#A6E3A1"), // Green
		Warning:     lipgloss.Color("#FAB387"), // Peach
		Danger:      lipgloss.Color("#F38BA8"), // Red
		Muted:       lipgloss.Color("#6C7086"), // Overlay0
		BgDark:      lipgloss.Color("#1E1E2E"), // Base
		BgCard:      lipgloss.Color("#313244"), // Surface0
		TextColor:   lipgloss.Color("#CDD6F4"), // Text
		TextDim:     lipgloss.Color("#9399B2"), // Subtext0
		HighlightBg: lipgloss.Color("#45475A"), // Surface1
	},
	{
		ID:          "nord",
		Name:        "Nordic Frost",
		Description: "Clean arctic ice blue, glacial frost, and snow",
		Primary:     lipgloss.Color("#88C0D0"), // Frost Cyan
		Secondary:   lipgloss.Color("#81A1C1"), // Frost Blue
		Accent:      lipgloss.Color("#B48EAD"), // Aurora Purple
		Success:     lipgloss.Color("#A3BE8C"), // Aurora Green
		Warning:     lipgloss.Color("#EBCB8B"), // Aurora Yellow
		Danger:      lipgloss.Color("#BF616A"), // Aurora Red
		Muted:       lipgloss.Color("#4C566A"), // Polar Night Muted
		BgDark:      lipgloss.Color("#2E3440"), // Polar Night Base
		BgCard:      lipgloss.Color("#3B4252"), // Polar Night Card
		TextColor:   lipgloss.Color("#ECEFF4"), // Snow Storm
		TextDim:     lipgloss.Color("#D8DEE9"), // Snow Dim
		HighlightBg: lipgloss.Color("#434C5E"), // Highlight
	},
	{
		ID:          "gruvbox",
		Name:        "Gruvbox Dark",
		Description: "Retro warm amber, terracotta, and earthy tones",
		Primary:     lipgloss.Color("#FABD2F"), // Bright Yellow/Gold
		Secondary:   lipgloss.Color("#8EC07C"), // Bright Aqua
		Accent:      lipgloss.Color("#FE8019"), // Bright Orange
		Success:     lipgloss.Color("#B8BB26"), // Bright Green
		Warning:     lipgloss.Color("#D79921"), // Neutral Yellow
		Danger:      lipgloss.Color("#FB4934"), // Bright Red
		Muted:       lipgloss.Color("#7C6F64"), // Gray
		BgDark:      lipgloss.Color("#282828"), // Dark Base
		BgCard:      lipgloss.Color("#3C3836"), // Dark Card
		TextColor:   lipgloss.Color("#EBDBB2"), // Light Foreground
		TextDim:     lipgloss.Color("#A89984"), // Light Muted
		HighlightBg: lipgloss.Color("#504945"), // Highlight
	},
	{
		ID:          "dracula",
		Name:        "Dracula",
		Description: "High-contrast vampire purple, cyan, and hot pink",
		Primary:     lipgloss.Color("#BD93F9"), // Purple
		Secondary:   lipgloss.Color("#8BE9FD"), // Cyan
		Accent:      lipgloss.Color("#FF79C6"), // Pink
		Success:     lipgloss.Color("#50FA7B"), // Green
		Warning:     lipgloss.Color("#F1FA8C"), // Yellow
		Danger:      lipgloss.Color("#FF5555"), // Red
		Muted:       lipgloss.Color("#6272A4"), // Comment
		BgDark:      lipgloss.Color("#282A36"), // Background
		BgCard:      lipgloss.Color("#383A59"), // Selection/Card
		TextColor:   lipgloss.Color("#F8F8F2"), // Foreground
		TextDim:     lipgloss.Color("#B0B4C8"), // Dim
		HighlightBg: lipgloss.Color("#44475A"), // Highlight
	},
	{
		ID:          "matrix",
		Name:        "Matrix Cyberpunk",
		Description: "Deep hacker phosphor green and terminal emerald",
		Primary:     lipgloss.Color("#00FF66"), // Neon Emerald
		Secondary:   lipgloss.Color("#33FF33"), // Bright Green
		Accent:      lipgloss.Color("#00CC44"), // Mid Green
		Success:     lipgloss.Color("#22DD55"), // Green
		Warning:     lipgloss.Color("#FFFF33"), // Neon Yellow
		Danger:      lipgloss.Color("#FF3333"), // Neon Red
		Muted:       lipgloss.Color("#1B4D2B"), // Dark Green Muted
		BgDark:      lipgloss.Color("#0D1A10"), // Dark Phosphor Base
		BgCard:      lipgloss.Color("#132818"), // Dark Card
		TextColor:   lipgloss.Color("#E0FFE8"), // Crisp Phosphor White
		TextDim:     lipgloss.Color("#5C9E6E"), // Muted Green
		HighlightBg: lipgloss.Color("#1D3B23"), // Highlight
	},
	{
		ID:          "monokai",
		Name:        "Monokai Pro",
		Description: "Crisp spectrum palette with vivid yellow, pink, and teal",
		Primary:     lipgloss.Color("#FFD866"), // Yellow
		Secondary:   lipgloss.Color("#78DCE8"), // Cyan
		Accent:      lipgloss.Color("#FF6188"), // Red/Pink
		Success:     lipgloss.Color("#A9DC76"), // Green
		Warning:     lipgloss.Color("#FC9867"), // Orange
		Danger:      lipgloss.Color("#FF6188"), // Red
		Muted:       lipgloss.Color("#727072"), // Muted
		BgDark:      lipgloss.Color("#221F22"), // Charcoal Base
		BgCard:      lipgloss.Color("#2D2A2E"), // Card
		TextColor:   lipgloss.Color("#FCFCFA"), // White
		TextDim:     lipgloss.Color("#939293"), // Dim
		HighlightBg: lipgloss.Color("#403E41"), // Highlight
	},
	{
		ID:          "rose-pine",
		Name:        "Rosé Pine",
		Description: "Alluring dusky pine, muted rosé, and gold",
		Primary:     lipgloss.Color("#EBBCBA"), // Rose
		Secondary:   lipgloss.Color("#9CCFD8"), // Foam
		Accent:      lipgloss.Color("#C4A7E7"), // Iris
		Success:     lipgloss.Color("#31748F"), // Pine
		Warning:     lipgloss.Color("#F6C177"), // Gold
		Danger:      lipgloss.Color("#EB6F92"), // Love
		Muted:       lipgloss.Color("#6E6A86"), // Muted
		BgDark:      lipgloss.Color("#191724"), // Base
		BgCard:      lipgloss.Color("#26233A"), // Surface
		TextColor:   lipgloss.Color("#E0DEF4"), // Text
		TextDim:     lipgloss.Color("#908CAA"), // Subtle
		HighlightBg: lipgloss.Color("#393552"), // Highlight
	},
	{
		ID:          "solarized",
		Name:        "Solarized Dark",
		Description: "Precision lab cyan, blue, and rich yellow",
		Primary:     lipgloss.Color("#268BD2"), // Blue
		Secondary:   lipgloss.Color("#2AA198"), // Cyan
		Accent:      lipgloss.Color("#D33682"), // Magenta
		Success:     lipgloss.Color("#859900"), // Green
		Warning:     lipgloss.Color("#B58900"), // Yellow
		Danger:      lipgloss.Color("#DC322F"), // Red
		Muted:       lipgloss.Color("#586E75"), // Base01
		BgDark:      lipgloss.Color("#002B36"), // Base03
		BgCard:      lipgloss.Color("#073642"), // Base02
		TextColor:   lipgloss.Color("#93A1A1"), // Base1
		TextDim:     lipgloss.Color("#657B83"), // Base00
		HighlightBg: lipgloss.Color("#0E4756"), // Highlight
	},
	{
		ID:          "monochrome",
		Name:        "Midnight Monochrome",
		Description: "Ultra-minimalist pure grayscale and bright white accents",
		Primary:     lipgloss.Color("#FFFFFF"), // Pure White
		Secondary:   lipgloss.Color("#D4D4D8"), // Zinc 300
		Accent:      lipgloss.Color("#A1A1AA"), // Zinc 400
		Success:     lipgloss.Color("#E4E4E7"), // Light Zinc
		Warning:     lipgloss.Color("#71717A"), // Mid Zinc
		Danger:      lipgloss.Color("#F43F5E"), // Rose
		Muted:       lipgloss.Color("#52525B"), // Zinc 600
		BgDark:      lipgloss.Color("#09090B"), // Zinc 950
		BgCard:      lipgloss.Color("#18181B"), // Zinc 900
		TextColor:   lipgloss.Color("#FAFAFA"), // Crisp White
		TextDim:     lipgloss.Color("#71717A"), // Dim
		HighlightBg: lipgloss.Color("#27272A"), // Zinc 800
	},
}

var CurrentTheme = AvailableThemes[0]

// ApplyTheme sets the active theme and re-initializes all UI styles
func ApplyTheme(themeID string) Theme {
	for _, t := range AvailableThemes {
		if t.ID == themeID {
			CurrentTheme = t
			rebuildStyles(t)
			return t
		}
	}
	CurrentTheme = AvailableThemes[0]
	rebuildStyles(CurrentTheme)
	return CurrentTheme
}

func rebuildStyles(t Theme) {
	PrimaryColor = t.Primary
	SecondaryColor = t.Secondary
	AccentColor = t.Accent
	SuccessColor = t.Success
	WarningColor = t.Warning
	DangerColor = t.Danger
	MutedColor = t.Muted
	BgDark = t.BgDark
	BgCard = t.BgCard
	TextColor = t.TextColor
	TextDim = t.TextDim
	HighlightBg = t.HighlightBg

	TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).Padding(0, 1)
	BannerStyle = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor)
	SubtitleStyle = lipgloss.NewStyle().Foreground(TextDim).Italic(true)

	SidebarStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(MutedColor).Padding(0, 1)
	SidebarFocusedStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(PrimaryColor).Padding(0, 1)

	ChatAreaStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(MutedColor).Padding(0, 1)
	ChatAreaFocusedStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(PrimaryColor).Padding(0, 1)

	UserListStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(MutedColor).Padding(0, 1)
	UserListFocusedStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(PrimaryColor).Padding(0, 1)

	ModalStyle = lipgloss.NewStyle().BorderStyle(lipgloss.DoubleBorder()).BorderForeground(SecondaryColor).Background(BgCard).Padding(1, 2)

	SectionHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor).MarginTop(1).MarginBottom(0)
	ChannelItemStyle = lipgloss.NewStyle().Foreground(TextColor).PaddingLeft(1)
	ChannelActiveStyle = lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).Background(HighlightBg).PaddingLeft(1)
	UnreadBadgeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(AccentColor).Padding(0, 1)

	StatusOnline = lipgloss.NewStyle().Foreground(SuccessColor).SetString("●")
	StatusAway = lipgloss.NewStyle().Foreground(WarningColor).SetString("●")
	StatusBusy = lipgloss.NewStyle().Foreground(DangerColor).SetString("●")

	TimestampStyle = lipgloss.NewStyle().Foreground(MutedColor).Faint(true)
	SenderStyle = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor)
	SenderSelfStyle = lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor)
	SystemMsgStyle = lipgloss.NewStyle().Foreground(WarningColor).Italic(true)
	MentionStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FEF08A")).Background(lipgloss.Color("#7F1D1D")).Padding(0, 1)
	TypingStyle = lipgloss.NewStyle().Foreground(MutedColor).Italic(true)

	PollBoxStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(SecondaryColor).Background(BgCard).Padding(0, 1).MarginLeft(4)
	PollHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor)
	PollBarFilled = lipgloss.NewStyle().Foreground(PrimaryColor).Bold(true)
	PollBarEmpty = lipgloss.NewStyle().Foreground(MutedColor)
	ReactionChipStyle = lipgloss.NewStyle().Foreground(TextColor).Background(BgCard).BorderStyle(lipgloss.NormalBorder()).BorderForeground(MutedColor).Padding(0, 1).MarginRight(1)
	FileCardStyle = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(AccentColor).Background(BgCard).Padding(0, 1).MarginLeft(4)
	EncryptedBadgeStyle = lipgloss.NewStyle().Bold(true).Foreground(SuccessColor).Background(HighlightBg).Padding(0, 1)
	EncryptedLockStyle = lipgloss.NewStyle().Bold(true).Foreground(WarningColor).Background(BgCard).Padding(0, 1)

	InputPromptStyle = lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor)
	HelpKeyStyle = lipgloss.NewStyle().Bold(true).Foreground(SecondaryColor)
	HelpDescStyle = lipgloss.NewStyle().Foreground(TextDim)
	ErrorStyle = lipgloss.NewStyle().Bold(true).Foreground(DangerColor)
	SuccessBadge = lipgloss.NewStyle().Bold(true).Foreground(SuccessColor)
}

func getSettingsFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".termchat_settings.json"
	}
	return filepath.Join(home, ".termchat_settings.json")
}

// LoadSettings loads saved user settings from home directory
func LoadSettings() UserSettings {
	path := getSettingsFilePath()
	data, err := os.ReadFile(path)
	if err != nil {
		return UserSettings{ThemeID: "tokyo-night"}
	}
	var s UserSettings
	if err := json.Unmarshal(data, &s); err != nil || s.ThemeID == "" {
		return UserSettings{ThemeID: "tokyo-night"}
	}
	return s
}

// SaveSettings persists user settings to disk
func SaveSettings(s UserSettings) error {
	path := getSettingsFilePath()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
