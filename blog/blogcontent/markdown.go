package blogcontent

import (
	"bytes"
	"fmt"
	"html/template"
	"net/url"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

type Heading struct {
	ID    string
	Title string
	Level int
}

func RenderMarkdown(body, mount string) (template.HTML, []Heading, error) {
	source := []byte(body)
	root := markdown.Parser().Parse(text.NewReader(source), parser.WithContext(parser.NewContext()))
	var headings []Heading
	used := make(map[string]bool)
	err := ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := node.(type) {
		case *ast.Link:
			node.Destination = mountedDestination(mount, node.Destination)
		case *ast.Image:
			node.Destination = mountedDestination(mount, node.Destination)
		}
		heading, ok := node.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		title := string(heading.Text(source))
		base := Slug(title)
		if base == "" {
			base = "section"
		}
		id := "article-" + base
		for suffix := 2; used[id]; suffix++ {
			id = fmt.Sprintf("article-%s-%d", base, suffix)
		}
		used[id] = true
		heading.SetAttributeString("id", []byte(id))
		if heading.Level <= 3 {
			headings = append(headings, Heading{ID: id, Title: title, Level: heading.Level})
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return "", nil, err
	}
	var rendered bytes.Buffer
	if err := markdown.Renderer().Render(&rendered, source, root); err != nil {
		return "", nil, err
	}
	// Goldmark escapes generated text and disables raw HTML and unsafe link targets by default.
	return template.HTML(rendered.String()), headings, nil
}

// Render old root-relative article and media links at the current mount.
func mountedDestination(mount string, destination []byte) []byte {
	if mount == "" || len(destination) == 0 || destination[0] != '/' {
		return destination
	}
	target, err := url.Parse(string(destination))
	if err != nil || target.Host != "" {
		return destination
	}
	section, _, _ := strings.Cut(strings.TrimPrefix(target.Path, "/"), "/")
	switch section {
	case "articles", "categories", "tags", "media", "rss.xml", "sitemap.xml", "en", "fa":
		return []byte(mountedPath(mount, string(destination)))
	default:
		return destination
	}
}

func ParseTags(value string) []Topic {
	var tags []Topic
	seen := make(map[string]bool)
	for _, item := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == '،' }) {
		item = strings.TrimSpace(item)
		slug := Slug(item)
		if slug == "" || seen[slug] {
			continue
		}
		seen[slug] = true
		tags = append(tags, Topic{Slug: slug, Name: item})
	}
	return tags
}
