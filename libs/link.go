package libs

import "charm.land/lipgloss/v2"

func Link(url, label string) string {
	if url == "" {
		return label
	}
	if label == "" {
		label = url
	}
	return lipgloss.NewStyle().Hyperlink(url).Render(label)
}
