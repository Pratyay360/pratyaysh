package libs

import (
	"context"
	"fmt"
	"strings"

	"charm.land/glamour/v2"
)

func Fetch(ctx context.Context, url string) (string, error) {
	body, err := httpGet(ctx, url, nil)
	if err != nil {
		return "", fmt.Errorf("fetch %s: %w", url, err)
	}
	return string(body), nil
}

func RenderMarkdown(source string, width int) (string, error) {
	if width <= 0 {
		width = 80
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithEnvironmentConfig(),
		glamour.WithWordWrap(width),
		glamour.WithPreservedNewLines(),
	)
	if err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}

	out, err := r.Render(stripFrontmatter(source))
	if err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}
	return out, nil
}

func stripFrontmatter(source string) string {
	rest, ok := strings.CutPrefix(source, "---\n")
	if !ok {
		rest, ok = strings.CutPrefix(source, "---\r\n")
		if !ok {
			return source
		}
	}
	for {
		line, after, found := strings.Cut(rest, "\n")
		if !found {
			return source
		}
		if strings.TrimSpace(line) == "---" {
			return after
		}
		rest = after
	}
}
