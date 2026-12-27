package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Pratyay360/pratyaysh/tabs"
)

const (
	minPanelWidth = 30
	maxPanelWidth = 100
)

const defaultHelp = "Tab/←→ • 1-4 switch • q quit • g/G scroll • ↑/↓ inside tabs • r refresh"

func (m model) View() tea.View {
	mainContent, footer := splitFooter(m.tabs[m.activeTab].View().Content)
	maxHeight := max(1, m.height-tabs.ChromeLines)

	lines := strings.Split(mainContent, "\n")
	totalLines := len(lines)
	offset := clampOffset(m.scrollOffset, totalLines, maxHeight)
	if totalLines > maxHeight {
		lines = lines[offset : offset+maxHeight]
	}

	help := footer
	if help == "" {
		help = lipgloss.NewStyle().Foreground(tabs.Muted).Render(defaultHelp)
	}
	if totalLines > maxHeight {
		help += lipgloss.NewStyle().Foreground(tabs.Muted).
			Render(fmt.Sprintf("  [%d/%d]", offset+maxHeight, totalLines))
	}

	parts := []string{
		renderTitle(),
		renderSubtitle(),
		"",
		renderTabRow(m.activeTab),
		"",
		renderPanel(strings.Join(lines, "\n"), m.panelWidth()),
		"",
		help,
	}

	body := strings.Join(parts, "\n")
	return tea.NewView(lipgloss.NewStyle().Margin(1).Render(body))
}

func splitFooter(content string) (main, footer string) {
	before, after, ok := strings.Cut(content, tabs.FooterSeparator)
	if !ok {
		return content, ""
	}
	return strings.TrimSpace(before), strings.TrimSpace(after)
}

func clampOffset(offset, total, height int) int {
	if total <= height {
		return 0
	}
	if offset == -1 || offset > total-height {
		return total - height
	}
	if offset < 0 {
		return 0
	}
	return offset
}

func (m model) panelWidth() int {
	return max(minPanelWidth, min(maxPanelWidth, m.width-4))
}

func renderTitle() string {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(tabs.Accent).
		Render("Pratyay Mitra Mustafi")
}

func renderSubtitle() string {
	return lipgloss.NewStyle().
		Foreground(tabs.Muted).
		Render("developer • curious human  •  ssh ssh.pratyay.online")
}

func renderTabRow(active int) string {
	labels := make([]string, len(tabNames))
	for i, name := range tabNames {
		style := lipgloss.NewStyle().
			MarginRight(2).
			Foreground(tabs.Muted)
		if i == active {
			style = style.
				Bold(true).
				Foreground(tabs.Bright).
				Background(tabs.Accent)
		}
		labels[i] = style.Render(fmt.Sprintf("%d %s", i+1, name))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, labels...)
}

func renderPanel(content string, width int) string {
	return lipgloss.NewStyle().
		Width(width).
		Margin(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(tabs.Subtle).
		Render(content)
}
