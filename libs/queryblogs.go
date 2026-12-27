package libs

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"
)

// BlogArticle represents a markdown file living in github.com/pratyay360/blogs_md.
type BlogArticle struct {
	Path    string `json:"path"`
	URL     string `json:"-"` // raw.githubusercontent.com URL
	Title   string `json:"-"`
	Summary string `json:"-"`
	Date    string `json:"-"`
	Type    string `json:"type"` // "blob" | "tree"
}

const (
	blogsTreeURL = "https://api.github.com/repos/pratyay360/blogs_md/git/trees/main?recursive=1"
	contentURL   = "https://raw.githubusercontent.com/pratyay360/blogs_md/main/"
)

// QueryBlogs fetches the full git tree and returns only markdown blobs.
func QueryBlogs(ctx context.Context) ([]BlogArticle, error) {
	body, err := httpGet(ctx, blogsTreeURL, map[string]string{
		"Accept":               "application/vnd.github+json",
		"X-GitHub-Api-Version": "2022-11-28",
	})
	if err != nil {
		return nil, fmt.Errorf("blogs: %w", err)
	}

	var result struct {
		Tree []BlogArticle `json:"tree"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("blogs: decode: %w", err)
	}

	out := make([]BlogArticle, 0, len(result.Tree))
	for _, a := range result.Tree {
		if a.Type != "blob" || !strings.HasSuffix(strings.ToLower(a.Path), ".md") {
			continue
		}
		a.Title = articleTitle(a.Path)
		a.URL = contentURL + a.Path
		out = append(out, a)
	}
	return out, nil
}

func articleTitle(articlePath string) string {
	base := path.Base(articlePath)
	title := strings.TrimSuffix(base, path.Ext(base))
	title = strings.ReplaceAll(title, "-", " ")
	return strings.ReplaceAll(title, "_", " ")
}
