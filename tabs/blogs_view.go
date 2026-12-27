package tabs

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Pratyay360/pratyaysh/libs"
)

func (b Blogs) View() tea.View {
	width := contentWidth(b.width)

	switch {
	case b.loading:
		return messageView(mutedStyle.Render("Fetching articles from blogs_md…"))
	case b.err != nil:
		body := strings.Join([]string{
			errorStyle.Render("Could not load blogs."),
			lipgloss.NewStyle().Width(width).Foreground(Muted).Render(b.err.Error()),
			"",
			mutedStyle.Render("r: retry"),
		}, "\n")
		return messageView(body)
	case len(b.articles) == 0:
		body := strings.Join([]string{
			mutedStyle.Render("Nothing published yet."),
			"",
			mutedStyle.Render("Add markdown files to github.com/pratyay360/blogs_md"),
			mutedStyle.Render("r: retry"),
		}, "\n")
		return messageView(body)
	}

	available := max(6, b.height-ChromeLines)
	content := b.twoColumnView(width, available)
	if width < 60 {
		content = b.stackedView(width, available)
	}

	help := mutedStyle.Render(fmt.Sprintf(
		"Up/Down j/k: select [%d/%d] • enter: reload • r: refresh • tab: switch • q: quit",
		b.selected+1, len(b.articles),
	))
	return tea.NewView(content + "\n" + FooterSeparator + "\n" + help)
}

func (b Blogs) twoColumnView(width, available int) string {
	listWidth := max(22, min(32, width/3))
	previewWidth := width - listWidth - 2

	list := strings.Join(b.articleRows(listWidth, available), "\n")
	listCol := lipgloss.NewStyle().Width(listWidth).PaddingRight(2).Render(list)
	preview := b.renderPreview(previewWidth, available)
	return lipgloss.JoinHorizontal(lipgloss.Top, listCol, preview)
}

func (b Blogs) stackedView(width, available int) string {
	listSize := min(len(b.articles), max(3, available/4))
	lines := b.articleRows(width, listSize)
	lines = append(lines, mutedStyle.Render(strings.Repeat("─", width)))
	if preview := b.renderPreview(width, available-len(lines)-1); preview != "" {
		lines = append(lines, strings.Split(preview, "\n")...)
	}
	return strings.Join(lines, "\n")
}

func messageView(body string) tea.View {
	help := mutedStyle.Render("g/G scroll • tab: switch • q: quit")
	return tea.NewView(body + "\n" + FooterSeparator + "\n" + help)
}

func (b Blogs) articleRows(listWidth, size int) []string {
	start, end := windowAround(b.selected, len(b.articles), size)
	rows := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		item := b.articles[i]
		marker, style := "  ", boldStyle
		if i == b.selected {
			marker, style = "> ", selectedStyle
		}
		title := truncateRunes(item.Title, max(1, listWidth-8))
		label := fmt.Sprintf("%s%2d  %s", marker, i+1, title)
		rows = append(rows, libs.Link(item.URL, style.Render(label)))
	}
	return rows
}

func windowAround(selected, total, size int) (int, int) {
	if total <= size {
		return 0, total
	}
	start := selected - size/2
	if start < 0 {
		start = 0
	}
	end := start + size
	if end > total {
		end = total
		start = end - size
	}
	return start, end
}

func truncateRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-1]) + "…"
}

func (b Blogs) renderPreview(width, maxLines int) string {
	switch {
	case b.previewLoading:
		return mutedStyle.Render("Loading preview…")
	case b.previewErr != nil:
		return errorStyle.Render("Preview failed: " + b.previewErr.Error())
	case b.preview == "":
		return ""
	}

	if maxLines < 1 {
		maxLines = 1
	}
	if rendered, err := libs.RenderMarkdown(b.preview, width); err == nil {
		return firstLines(strings.TrimSpace(rendered), maxLines)
	}
	return firstLines(b.preview, maxLines)
}

func firstLines(s string, max int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= max {
		return s
	}
	if max == 1 {
		return strings.TrimRight(lines[0], " ") + " …"
	}
	return strings.Join(append(lines[:max-1], mutedStyle.Render("…")), "\n")
}
