package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	wishtea "charm.land/wish/v2/bubbletea"
	"github.com/Pratyay360/pratyaysh/tabs"
)

var tabNames = []string{
	"About",
	"Projects",
	"Blogs",
	"Contact",
}

type model struct {
	width        int
	height       int
	activeTab    int
	scrollOffset int
	tabs         []tea.Model
}

func teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, ok := sess.Pty()

	w, h := 80, 24
	if ok {
		w = pty.Window.Width
		h = pty.Window.Height
	}

	return newModel(w, h), wishtea.MakeOptions(sess)
}

func newModel(width, height int) model {
	return model{
		width:  width,
		height: height,
		tabs: []tea.Model{
			tabs.NewAbout(width),
			tabs.NewProjects(width),
			tabs.NewBlogs(width, height),
			tabs.NewContact(),
		},
	}
}

func (m model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.tabs))
	for _, t := range m.tabs {
		if cmd := t.Init(); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		for i := range m.tabs {
			m.tabs[i], _ = m.tabs[i].Update(msg)
		}
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKey(msg)

	default:
		return m.updateTabs(msg)
	}
}

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		return m, tea.Quit
	case "tab", "right", "l":
		m.switchTab((m.activeTab + 1) % len(m.tabs))
		return m, nil
	case "shift+tab", "left", "h":
		m.switchTab((m.activeTab - 1 + len(m.tabs)) % len(m.tabs))
		return m, nil
	case "1", "2", "3", "4":
		if idx := int(msg.String()[0] - '1'); idx < len(m.tabs) {
			m.switchTab(idx)
		}
		return m, nil
	case "g":
		m.scrollOffset = 0
		return m, nil
	case "G":
		m.scrollOffset = -1
		return m, nil
	default:
		var cmd tea.Cmd
		m.tabs[m.activeTab], cmd = m.tabs[m.activeTab].Update(msg)
		return m, cmd
	}
}

func (m *model) switchTab(idx int) {
	m.activeTab = idx
	m.scrollOffset = 0
}

func (m model) updateTabs(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := make([]tea.Cmd, 0, len(m.tabs))
	for i := range m.tabs {
		var cmd tea.Cmd
		m.tabs[i], cmd = m.tabs[i].Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return m, tea.Batch(cmds...)
}
