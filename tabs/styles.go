package tabs

import "charm.land/lipgloss/v2"

const (
	// FooterSeparator splits scrollable tab content from the pinned footer.
	FooterSeparator = "---FOOTER---"
	// ChromeLines is the vertical space used by the app shell outside tab content:
	// outer margin, header, panel border/margin, and one bottom help line.
	ChromeLines = 13
)

var (
	Accent = lipgloss.Color("205")
	Muted  = lipgloss.Color("243")
	Subtle = lipgloss.Color("238")
	Bright = lipgloss.Color("230")
	Danger = lipgloss.Color("203")
)

var (
	mutedStyle    = lipgloss.NewStyle().Foreground(Muted)
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(Accent)
	boldStyle     = lipgloss.NewStyle().Bold(true)
	errorStyle    = lipgloss.NewStyle().Foreground(Danger).Bold(true)
)

func contentWidth(width int) int {
	return max(20, min(92, width-12))
}
