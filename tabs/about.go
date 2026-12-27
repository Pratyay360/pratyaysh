package tabs

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Pratyay360/pratyaysh/about"
	"github.com/Pratyay360/pratyaysh/libs"
)

type About struct {
	width    int
	rendered string
}

func NewAbout(width int) About {
	return About{width: width}.renderContent()
}

func (a About) renderContent() About {
	if rendered, err := about.RenderMarkdown(contentWidth(a.width)); err == nil {
		a.rendered = rendered
	} else {
		a.rendered = about.AboutMD
	}
	return a
}

func (a About) Init() tea.Cmd { return nil }

func (a About) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a = a.renderContent()
	case tea.KeyPressMsg:
		if msg.String() == "r" {
			a = a.renderContent()
		}
	}
	return a, nil
}

func (a About) View() tea.View {
	width := contentWidth(a.width)
	rendered := a.rendered
	if rendered == "" {
		rendered = about.AboutMD
	}

	avail := lipgloss.NewStyle().
		Width(width).
		Foreground(Muted).
		Render("Available via SSH • " + libs.Link("https://pratyay.online", "pratyay.online"))

	mainContent := strings.Join([]string{rendered, "", avail, ""}, "\n")
	help := mutedStyle.Render("r: reload • g/G scroll • tab to switch")
	return tea.NewView(mainContent + "\n" + FooterSeparator + "\n" + help)
}
