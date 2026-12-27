package tabs

import (
	"context"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/Pratyay360/pratyaysh/libs"
)

const maxPreviewBytes = 1200

type blogsLoadedMsg struct {
	articles []libs.BlogArticle
	err      error
}

type blogsPreviewMsg struct {
	content string
	err     error
	url     string
}

type Blogs struct {
	width    int
	height   int
	selected int
	articles []libs.BlogArticle
	loading  bool
	err      error

	preview        string
	previewURL     string
	previewLoading bool
	previewErr     error
}

func NewBlogs(width, height int) Blogs {
	return Blogs{width: width, height: height, loading: true}
}

func (b Blogs) Init() tea.Cmd {
	return fetchBlogs
}

func fetchBlogs() tea.Msg {
	articles, err := libs.QueryBlogs(context.Background())
	return blogsLoadedMsg{articles: articles, err: err}
}

func fetchPreview(url string) tea.Cmd {
	return func() tea.Msg {
		content, err := libs.Fetch(context.Background(), url)
		if err != nil {
			return blogsPreviewMsg{err: err, url: url}
		}
		return blogsPreviewMsg{content: truncatePreview(content), url: url}
	}
}

func truncatePreview(s string) string {
	if len(s) <= maxPreviewBytes {
		return s
	}
	cut := maxPreviewBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "\n\n… (truncated)"
}

func (b Blogs) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		b.width = msg.Width
		b.height = msg.Height

	case blogsLoadedMsg:
		b.loading = false
		b.err = msg.err
		b.articles = msg.articles
		b.selected = 0
		if len(b.articles) > 0 {
			return b.selectIndex(0)
		}

	case blogsPreviewMsg:
		if b.previewURL != "" && msg.url != b.previewURL {
			return b, nil
		}
		b.previewLoading = false
		b.previewErr = msg.err
		b.preview = msg.content
		b.previewURL = msg.url

	case tea.KeyPressMsg:
		return b.handleKey(msg.String())
	}
	return b, nil
}

func (b Blogs) handleKey(key string) (tea.Model, tea.Cmd) {
	if key == "r" {
		b.loading, b.err, b.articles = true, nil, nil
		b.preview = ""
		return b, fetchBlogs
	}
	if b.loading || b.err != nil || len(b.articles) == 0 {
		return b, nil
	}

	switch key {
	case "up", "k":
		return b.selectIndex((b.selected - 1 + len(b.articles)) % len(b.articles))
	case "down", "j":
		return b.selectIndex((b.selected + 1) % len(b.articles))
	case "enter":
		return b.selectIndex(b.selected)
	}
	return b, nil
}

func (b Blogs) selectIndex(idx int) (tea.Model, tea.Cmd) {
	b.selected = idx
	b.previewLoading = true
	b.previewErr = nil
	b.previewURL = b.articles[idx].URL
	return b, fetchPreview(b.previewURL)
}
