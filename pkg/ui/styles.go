package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// Palette definitions
var (
	PrimaryColor   = lipgloss.Color("#7D56F4") // Vibrant Purple
	SecondaryColor = lipgloss.Color("#00D2FF") // Cyan
	AccentColor    = lipgloss.Color("#EC4899") // Hot Pink
	SuccessColor   = lipgloss.Color("#10B981") // Emerald Green
	WarningColor   = lipgloss.Color("#F59E0B") // Amber
	DangerColor    = lipgloss.Color("#EF4444") // Red
	MutedColor     = lipgloss.Color("#64748B") // Slate Gray
	BgDark         = lipgloss.Color("#0F172A") // Deep Slate
	BgCard         = lipgloss.Color("#1E293B") // Slate Card
	TextColor      = lipgloss.Color("#F8FAFC") // Crisp White
	TextDim        = lipgloss.Color("#94A3B8") // Muted Text
	HighlightBg    = lipgloss.Color("#312E81") // Indigo Glow
)

// UI Component Styles
var (
	// App Header & Titles
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(PrimaryColor).
			Padding(0, 1)

	BannerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SecondaryColor)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(TextDim).
			Italic(true)

	// Panels & Boxes
	SidebarStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(MutedColor).
			Padding(0, 1)

	SidebarFocusedStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(PrimaryColor).
				Padding(0, 1)

	ChatAreaStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(MutedColor).
			Padding(0, 1)

	ChatAreaFocusedStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(PrimaryColor).
				Padding(0, 1)

	UserListStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(MutedColor).
			Padding(0, 1)

	UserListFocusedStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(PrimaryColor).
				Padding(0, 1)

	ModalStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.DoubleBorder()).
			BorderForeground(SecondaryColor).
			Background(BgCard).
			Padding(1, 2)

	// Items in lists
	SectionHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(SecondaryColor).
				MarginTop(1).
				MarginBottom(0)

	ChannelItemStyle = lipgloss.NewStyle().
				Foreground(TextColor).
				PaddingLeft(1)

	ChannelActiveStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(PrimaryColor).
				Background(HighlightBg).
				PaddingLeft(1)

	UnreadBadgeStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(AccentColor).
				Padding(0, 1)

	// User status indicators
	StatusOnline = lipgloss.NewStyle().Foreground(SuccessColor).SetString("●")
	StatusAway   = lipgloss.NewStyle().Foreground(WarningColor).SetString("●")
	StatusBusy   = lipgloss.NewStyle().Foreground(DangerColor).SetString("●")

	// Message styling
	TimestampStyle = lipgloss.NewStyle().
			Foreground(MutedColor).
			Faint(true)

	SenderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SecondaryColor)

	SenderSelfStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(PrimaryColor)

	SystemMsgStyle = lipgloss.NewStyle().
			Foreground(WarningColor).
			Italic(true)

	MentionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FEF08A")).
			Background(lipgloss.Color("#7F1D1D")).
			Padding(0, 1)

	TypingStyle = lipgloss.NewStyle().
			Foreground(MutedColor).
			Italic(true)

	// Advanced Feature Styles: Polls, Reactions, Files, E2EE
	PollBoxStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(SecondaryColor).
			Background(BgCard).
			Padding(0, 1).
			MarginLeft(4)

	PollHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SecondaryColor)

	PollBarFilled = lipgloss.NewStyle().
			Foreground(PrimaryColor).
			Bold(true)

	PollBarEmpty = lipgloss.NewStyle().
			Foreground(MutedColor)

	ReactionChipStyle = lipgloss.NewStyle().
				Foreground(TextColor).
				Background(BgCard).
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(MutedColor).
				Padding(0, 1).
				MarginRight(1)

	FileCardStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(AccentColor).
			Background(BgCard).
			Padding(0, 1).
			MarginLeft(4)

	EncryptedBadgeStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#10B981")).
				Background(lipgloss.Color("#064E3B")).
				Padding(0, 1)

	EncryptedLockStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(WarningColor).
				Background(lipgloss.Color("#78350F")).
				Padding(0, 1)

	// Input box
	InputPromptStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(PrimaryColor)

	HelpKeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SecondaryColor)

	HelpDescStyle = lipgloss.NewStyle().
			Foreground(TextDim)

	ErrorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(DangerColor)

	SuccessBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(SuccessColor)
)

// UserColor returns a deterministic aesthetic color for a username
func UserColor(username string) lipgloss.Style {
	colors := []lipgloss.Color{
		lipgloss.Color("#38BDF8"), // Sky
		lipgloss.Color("#818CF8"), // Indigo
		lipgloss.Color("#A78BFA"), // Violet
		lipgloss.Color("#F472B6"), // Pink
		lipgloss.Color("#FB7185"), // Rose
		lipgloss.Color("#34D399"), // Emerald
		lipgloss.Color("#FBBF24"), // Amber
		lipgloss.Color("#2DD4BF"), // Teal
		lipgloss.Color("#60A5FA"), // Blue
	}
	var hash uint32
	for _, c := range username {
		hash = hash*31 + uint32(c)
	}
	idx := hash % uint32(len(colors))
	return lipgloss.NewStyle().Bold(true).Foreground(colors[idx])
}
