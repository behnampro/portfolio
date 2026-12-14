package main

import (
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"testing"
	"time"

	"app/bootstrap"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

func TestBlogPublishing(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" && os.Getenv("APP_ENV") == "testing" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run the PostgreSQL integration test")
	}

	const base = "http://blog.example.test"
	const mount = "/blog"
	t.Setenv("OWNER_PASSWORD", "testing-password-123")
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_URL": base + mount, "DATABASE_URL": databaseURL, "SESSION_DRIVER": "database",
	}), laraveltest.RefreshDatabase, laraveltest.FakeDisk("local"))
	now := time.Date(2026, 12, 13, 14, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	client.Command("admin:create Editor editor@example.test").AssertSuccessful()

	client.Get(base + "/healthz").AssertOK()
	client.WithoutRedirects().Get(base + mount).AssertMovedPermanently().AssertRedirect(mount + "/en")
	client.Get(base+mount+"/en").AssertOK().AssertHeader("Content-Language", "en")
	client.Get(base+mount+"/fa").AssertOK().AssertHeader("Content-Language", "fa")
	client.Get(base + mount + "/admin").AssertRedirect(mount + "/login")
	client.Post(base+mount+"/login", url.Values{
		"email": {"editor@example.test"}, "password": {"testing-password-123"},
	}).AssertRedirect(mount + "/admin")
	client.Get(base + mount + "/admin/posts/new").AssertOK().AssertSee("New article")
	client.PostJSON(base+mount+"/admin/markdown-preview", map[string]string{
		"body": "## Heading\n\n<script>alert(1)</script>\n\n[Unsafe](javascript:alert%281%29)",
	}).AssertOK().AssertSeeHTML(`<h2 id="article-heading">Heading</h2>`).AssertDontSeeHTML("<script>").AssertDontSeeHTML(`href="javascript:`)

	client.Upload(base+mount+"/admin/media", url.Values{"alt": {"Diagram"}}, webtest.FakeImage("image", "diagram.png", 32, 24)).
		AssertRedirect(mount + "/admin/media")
	media, err := db.SelectOne[string](client.Context(), `select path from blog_media where alt = ?`, "Diagram")
	if err != nil {
		t.Fatal(err)
	}
	client.Get(base + mount + "/admin/media").AssertOK().AssertSee("Media library")
	client.Get(base+mount+media).AssertOK().AssertHeader("Content-Type", "image/png")
	public := client.NewBrowser()
	public.Get(base + mount + media).AssertNotFound()

	english := url.Values{
		"title": {"Deploy with confidence"}, "slug": {"deployment"}, "excerpt": {"A guide to Go deployment"},
		"body": {"## Rolling releases\n\nDeploy Go safely."}, "language": {"en"}, "status": {"draft"},
		"category": {"Operations"}, "tags": {"Go, PostgreSQL"}, "cover": {media}, "cover_alt": {"Diagram"},
	}
	englishEditor := createArticle(t, client, base+mount, english)
	englishID := path.Base(englishEditor)
	client.Get(base+englishEditor+"/preview").AssertOK().AssertSee("Deploy with confidence").AssertHeader("Cache-Control", "no-store")
	public.Get(base + englishEditor + "/preview").AssertRedirect(mount + "/login")
	public.Get(base + mount + "/en/articles/deployment").AssertNotFound()

	// Scheduling keeps the post, its image, and its feed entry private until the same UTC cutoff.
	english.Set("status", "published")
	english.Set("version", "1")
	english.Set("published_at", now.Add(time.Hour).Format("2006-01-02T15:04"))
	client.Post(base+englishEditor, english).AssertRedirect(englishEditor)
	client.Get(base + mount + "/admin").AssertOK().AssertSee("Scheduled")
	public.Get(base + mount + "/en/articles/deployment").AssertNotFound()
	public.Get(base + mount + "/en/rss.xml").AssertOK().AssertDontSee("Deploy with confidence")
	public.Get(base + mount + media).AssertNotFound()
	client.Travel(time.Hour)
	public.Get(base + mount + "/en/articles/deployment").AssertOK().AssertSee("Deploy with confidence")
	public.Get(base + mount + media).AssertOK()
	public.Get(base + mount + "/en/rss.xml").AssertOK().AssertSee("Deploy with confidence")

	persian := url.Values{
		"title": {"استقرار مطمئن"}, "slug": {"deployment"}, "excerpt": {"راهنمای انتشار کد"},
		"body": {"## راهنما\n\nنکته‌ای درباره کد و پردازش."}, "language": {"fa"}, "status": {"published"},
		"category": {"عملیات"}, "tags": {"Go، پیاده‌سازی"}, "translation_id": {englishID},
	}
	createArticle(t, client, base+mount, persian)
	public.Get(base + mount + "/en/articles/deployment").AssertOK().
		AssertSeeHTML(`hreflang="fa"`).AssertSeeHTML(base + mount + "/fa/articles/deployment")
	public.Get(base+mount+"/fa/articles/deployment").AssertOK().AssertSee("استقرار مطمئن").
		AssertHeader("Content-Language", "fa").
		AssertSeeHTML(`<link rel="alternate" href="` + base + mount + `/en/articles/deployment" hreflang="en">`)
	public.Get(base + mount + "/en/articles").AssertOK().AssertDontSee("استقرار مطمئن")
	public.Get(base + mount + "/fa/articles?q=" + url.QueryEscape("كد")).AssertOK().AssertSee("استقرار مطمئن").AssertDontSee("Deploy with confidence")
	public.Get(base + mount + "/en/categories/operations").AssertOK().AssertSee("Deploy with confidence")
	public.Get(base + mount + "/en/tags/go").AssertOK().AssertSee("Deploy with confidence")
	public.Get(base + mount + "/fa/tags/go").AssertOK().AssertSee("استقرار مطمئن")
	public.Get(base + mount + "/fa/rss.xml").AssertOK().AssertSee("استقرار مطمئن").AssertDontSee("Deploy with confidence")
	public.Get(base + mount + "/sitemap.xml").AssertOK().AssertSee(base + mount + "/fa/articles/deployment")
	public.WithoutRedirects().Get(base + mount + "/articles/deployment").AssertMovedPermanently().AssertRedirect(mount + "/en/articles/deployment")

	// A paired record requires the current version and keeps its alias when the slug changes.
	english.Set("translation_id", "0")
	english.Set("slug", "deploy-guide")
	english.Set("version", "2")
	client.From(base+englishEditor).Post(base+englishEditor, english).AssertRedirect(englishEditor)
	public.Get(base + mount + "/en/articles/deploy-guide").AssertNotFound()
	var version int
	id, _ := strconv.ParseInt(englishID, 10, 64)
	version, err = db.SelectOne[int](client.Context(), `select version from posts where id = ?`, id)
	if err != nil {
		t.Fatal(err)
	}
	english.Set("version", strconv.Itoa(version))
	client.Post(base+englishEditor, english).AssertRedirect(englishEditor)
	public.WithoutRedirects().Get(base + mount + "/en/articles/deployment").AssertMovedPermanently().AssertRedirect(mount + "/en/articles/deploy-guide")
	public.Get(base + mount + "/fa/articles/deployment").AssertOK().
		AssertSeeHTML(`href="` + mount + `/en" lang="en" hreflang="en"`).
		AssertDontSeeHTML(`<link rel="alternate" href="` + base + mount + `/en" hreflang="en">`).
		AssertDontSeeHTML(`<link rel="alternate" href="` + base + mount + `/en/articles/deploy-guide" hreflang="en">`)
	english.Set("title", "Temporary revision")
	english.Set("version", strconv.Itoa(version+1))
	client.Post(base+englishEditor, english).AssertRedirect(englishEditor)
	client.Post(base+englishEditor+"/revisions/1", url.Values{"version": {strconv.Itoa(version + 2)}}).AssertRedirect(englishEditor)
	public.Get(base + mount + "/en/articles/deploy-guide").AssertOK().AssertSee("Deploy with confidence").AssertDontSee("Temporary revision")

	client.Post(base+mount+"/logout", nil).AssertRedirect(mount + "/login")
	client.Get(base + mount + "/admin").AssertRedirect(mount + "/login")
}

func createArticle(t *testing.T, client *laraveltest.Client, base string, data url.Values) string {
	t.Helper()
	response := client.WithoutRedirects().Post(base+"/admin/posts", data).AssertStatus(http.StatusSeeOther)
	location := response.Header.Get("Location")
	if _, err := strconv.ParseInt(path.Base(location), 10, 64); err != nil {
		t.Fatalf("article creation redirected to %q", location)
	}
	return location
}
