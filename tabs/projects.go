package tabs

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Pratyay360/pratyaysh/projects"
)

type Projects struct {
	width    int
	rendered string
}

func NewProjects(width int) Projects {
	return Projects{width: width}.renderContent()
}

func (p Projects) renderContent() Projects {
	if rendered, err := projects.RenderMarkdown(contentWidth(p.width)); err == nil {
		p.rendered = rendered
	} else {
		p.rendered = projects.ProjectMD
	}
	return p
}

func (p Projects) Init() tea.Cmd { return nil }

func (p Projects) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width = msg.Width
		p = p.renderContent()
	case tea.KeyPressMsg:
		if msg.String() == "r" {
			p = p.renderContent()
		}
	}
	return p, nil
}

func (p Projects) View() tea.View {
	rendered := p.rendered
	if rendered == "" {
		rendered = projects.ProjectMD
	}
	help := mutedStyle.Render("r: reload • g/G scroll • tab to switch")
	return tea.NewView(rendered + "\n" + FooterSeparator + "\n" + help)
}
