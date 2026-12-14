package main

import (
	"strings"
	"testing"

	"app/blogcontent"
	"app/bootstrap"

	"go.laravel.com/laraveltest"
)

func TestBlogMount(t *testing.T) {
	for _, mount := range []string{"", "/blog"} {
		t.Run("mount="+mount, func(t *testing.T) {
			const base = "http://example.test"
			client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
				"APP_URL": base + mount, "SESSION_COOKIE": "blog_session", "SESSION_DRIVER": "memory",
			}))
			login := client.Get(base + mount + "/login").AssertOK().
				AssertSeeHTML(`action="` + mount + `/login"`).
				AssertSeeHTML(`href="` + mount + `/blog.css"`).
				AssertSeeHTML(`href="` + mount + `/en/rss.xml"`)
			for _, cookieName := range []string{"blog_session", "XSRF-TOKEN"} {
				cookie := login.Cookie(cookieName)
				want := mount
				if want == "" {
					want = "/"
				}
				if cookie == nil || cookie.Path != want {
					t.Errorf("cookie %s: got %v, want path %q", cookieName, cookie, want)
				}
			}
			client.Get(base + mount + "/admin").AssertRedirect(mount + "/login")
			client.Get(base + mount + "/blog.css").AssertOK()
			client.Get(base + mount + "/blog-editor.js").AssertOK()
			client.Get(base + mount + "/fonts/IBM-Plex-Mono-Regular.woff2").AssertOK()
			client.Get(base + mount + "/robots.txt").AssertOK().
				AssertSee("Disallow: " + mount + "/admin").
				AssertSee("Sitemap: " + base + mount + "/sitemap.xml")
		})
	}
}

func TestMountedMarkdownLinks(t *testing.T) {
	markup, _, err := blogcontent.RenderMarkdown(
		"![diagram](/media/diagram.png) [article](/articles/example?q=go#section) [other](/contact) [remote](//example.test/media/image.png)",
		"/blog",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`src="/blog/media/diagram.png"`,
		`href="/blog/articles/example?q=go#section"`,
		`href="/contact"`,
		`href="//example.test/media/image.png"`,
	} {
		if !strings.Contains(string(markup), want) {
			t.Errorf("Markdown output %s is missing %s", markup, want)
		}
	}
}
