package blogcontent

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func AdminPage(r *web.Request) *web.Response {
	page, ok := pageNumber(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	const adminPageSize = 25
	posts, err := AdminPosts(r, date.Now(r).UTC(), adminPageSize+1, (page-1)*adminPageSize)
	if err != nil {
		return web.Fail(err)
	}
	if page > 1 && len(posts) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	data := listPage{Posts: posts}
	if page > 1 {
		data.Previous = listingURL(r, "", page-1)
	}
	if len(posts) > adminPageSize {
		data.Posts = posts[:adminPageSize]
		data.Next = listingURL(r, "", page+1)
	}
	return adminView(r, "Articles", "blog.admin", data)
}

type editorPage struct {
	Post         Post
	Action       string
	Media        []Media
	Revisions    []Revision
	Translations []Post
}

func Create(r *web.Request) *web.Response {
	return editor(r, Post{Language: "en", Status: "draft"})
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}
	post, err := AdminPost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return editor(r, post)
}

func editor(r *web.Request, post Post) *web.Response {
	page := editorPage{Post: post, Action: SitePath(r, "/admin/posts")}
	if post.ID != 0 {
		page.Action = editorURL(r, post.ID)
		revisions, err := Revisions(r, post.ID)
		if err != nil {
			return web.Fail(err)
		}
		page.Revisions = revisions
	}
	media, err := listMedia(r)
	if err != nil {
		return web.Fail(err)
	}
	if post.Cover != "" {
		found := false
		for _, image := range media {
			if image.Path == post.Cover {
				found = true
				break
			}
		}
		if !found {
			current, err := db.SelectOne[Media](r, `select id, path, alt from blog_media where path = ?`, post.Cover)
			if err != nil && !db.IsNotFound(err) {
				return web.Fail(err)
			}
			if err == nil {
				media = append(media, current)
			}
		}
	}
	page.Media = media
	page.Translations, err = translationChoices(r, post.ID)
	if err != nil {
		return web.Fail(err)
	}
	return adminView(r, "Edit article", "blog.editor", page)
}

func editorURL(r *web.Request, id int64) string {
	return SitePath(r, fmt.Sprintf("/admin/posts/%d", id))
}

func adminView(r *web.Request, title, view string, data any) *web.Response {
	head.Merge(r, head.Head{Title: title, Robots: "noindex, nofollow"})
	return web.View(view, data).WithHeader("Cache-Control", "no-store")
}

type postForm struct {
	Title         string `json:"title"`
	Slug          string `json:"slug"`
	Excerpt       string `json:"excerpt"`
	Body          string `json:"body"`
	Language      string `json:"language"`
	Category      string `json:"category"`
	Tags          string `json:"tags"`
	Cover         string `json:"cover"`
	CoverAlt      string `json:"cover_alt"`
	Status        string `json:"status"`
	PublishedAt   string `json:"published_at"`
	Version       int    `json:"version"`
	TranslationID int64  `json:"translation_id"`
}

func (f *postForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Slug, rule.Max(120)),
		rule.Field(&f.Excerpt, rule.Max(500)),
		rule.Field(&f.Body, rule.Max(250000)),
		rule.Field(&f.Language, rule.Required, rule.In("en", "fa")),
		rule.Field(&f.Category, rule.Max(80)),
		rule.Field(&f.Tags, rule.Max(1000)),
		rule.Field(&f.Cover, rule.Max(255)),
		rule.Field(&f.CoverAlt, rule.Max(250)),
		rule.Field(&f.Status, rule.Required, rule.In("draft", "published", "archived")),
		rule.Field(&f.PublishedAt, rule.Max(16)),
		rule.Field(&f.Version, rule.Min(0)),
		rule.Field(&f.TranslationID, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response { return saveForm(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}
	return saveForm(r, id)
}

func saveForm(r *web.Request, id int64) *web.Response {
	form, err := r.Validate[postForm]()
	if err != nil {
		return web.Fail(err)
	}
	post := Post{
		ID: id, Slug: Slug(form.Slug), Title: form.Title, Excerpt: form.Excerpt, Body: form.Body,
		Language: form.Language, Category: form.Category, CategorySlug: Slug(form.Category),
		Cover: form.Cover, CoverAlt: form.CoverAlt, Status: form.Status, Version: form.Version, Tags: ParseTags(form.Tags),
		TranslationID: form.TranslationID,
	}
	if id == 0 {
		post.Version = 0
	}
	if post.Slug == "" {
		post.Slug = Slug(post.Title)
	}
	if length := utf8.RuneCountInString(post.Slug); length == 0 || length > 120 {
		return web.Invalid("slug", "Use one to 120 letters or numbers in the article address.")
	}
	if post.Category != "" && post.CategorySlug == "" {
		return web.Invalid("category", "Use letters or numbers in the category name.")
	}
	if len(post.Tags) > 15 {
		return web.Invalid("tags", "Add up to 15 tags per article.")
	}
	for _, tag := range post.Tags {
		if utf8.RuneCountInString(tag.Name) > 80 {
			return web.Invalid("tags", "Keep each tag within 80 characters.")
		}
	}
	if post.Cover != "" {
		_, err := db.SelectOne[Media](r, `select id, path, alt from blog_media where path = ?`, post.Cover)
		if db.IsNotFound(err) {
			return web.Invalid("cover", "Choose an image from the media library.")
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	now := date.Now(r).UTC()
	if form.PublishedAt != "" {
		published, err := time.Parse("2006-01-02T15:04", form.PublishedAt)
		if err != nil {
			return web.Invalid("published_at", "Enter a valid UTC date and time.")
		}
		post.PublishedAt = &published
	}
	if post.Status == "published" {
		if strings.TrimSpace(post.Body) == "" {
			return web.Invalid("body", "Write the article before publishing it.")
		}
		if post.PublishedAt == nil {
			post.PublishedAt = &now
		}
	}
	id, err = Save(r, post, now)
	if errors.Is(err, ErrSlugTaken) {
		return web.Invalid("slug", "This article address is already in use.")
	}
	if errors.Is(err, ErrTranslation) {
		return web.Invalid("translation_id", "Choose an unpaired article in the other language.")
	}
	if errors.Is(err, ErrStalePost) {
		return web.Back().With("status", "A more recent version exists. Reload the page before editing again.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(editorURL(r, id)).WithStatus(http.StatusSeeOther).With("status", "Article saved.")
}

func Preview(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}
	post, err := AdminPost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Preview · " + post.Title, Robots: "noindex, nofollow"})
	return renderArticle(r, newLocalePage(r, post.Language), post, nil, true)
}

func MarkdownPreview(r *web.Request) *web.Response {
	form, err := r.Bind[struct {
		Body string `json:"body"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Body) > 1_000_000 {
		return web.Abort(http.StatusRequestEntityTooLarge)
	}
	markup, _, err := RenderMarkdown(form.Body, mountFrom(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(markup)).WithHeader("Cache-Control", "no-store")
}

func RestoreRevision(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}
	version, err := r.PathInt("revision")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[struct {
		Version int `json:"version"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	currentURL := editorURL(r, id)
	err = Restore(r, id, int(version), form.Version, date.Now(r).UTC())
	if errors.Is(err, ErrStalePost) {
		return web.Redirect(currentURL).WithStatus(http.StatusSeeOther).With("status", "A more recent version exists. Review it before restoring.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(currentURL).WithStatus(http.StatusSeeOther).With("status", "Revision restored.")
}

type Media struct {
	ID   int64
	Path string
	Alt  string
}

func listMedia(ctx context.Context) ([]Media, error) {
	return db.Select[Media](ctx, `select id, path, alt from blog_media order by id desc limit 200`)
}

func MediaLibrary(r *web.Request) *web.Response {
	media, err := listMedia(r)
	if err != nil {
		return web.Fail(err)
	}
	return adminView(r, "Media library", "blog.media", media)
}

type uploadForm struct {
	Image *web.Upload `json:"image"`
	Alt   string      `json:"alt"`
}

func (f *uploadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Image, rule.Max(5120)),
		rule.Field(&f.Alt, rule.Max(250)),
	)
}

func UploadImage(r *web.Request) *web.Response {
	form, err := r.Validate[uploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	disk := storage.Use("local")
	stored, err := form.Image.Store(r, disk, "blog-media")
	if err != nil {
		return web.Fail(err)
	}
	mediaPath := "/media/" + path.Base(stored)
	err = db.Table("blog_media").Insert(r, db.Values{"path": mediaPath, "alt": form.Alt, "created_at": date.Now(r).UTC()})
	if err != nil {
		return web.Fail(errors.Join(err, disk.Delete(r, stored)))
	}
	return web.Redirect(SitePath(r, "/admin/media")).WithStatus(http.StatusSeeOther).With("status", "Image uploaded.")
}

func MediaImage(r *web.Request) *web.Response {
	filename := r.PathValue("name")
	if filename == "" || path.Base(filename) != filename || strings.ContainsAny(filename, "%_\\") {
		return web.Abort(http.StatusNotFound)
	}
	mediaPath := "/media/" + filename
	var err error
	if auth.Check(r) {
		_, err = db.SelectOne[int64](r, `select id from blog_media where path = ?`, mediaPath)
	} else {
		_, err = db.SelectOne[int64](r, `select m.id from blog_media m where m.path = ? and exists (
			select 1 from posts p where `+visible+` and (p.cover = m.path or p.body like ?)
		)`, mediaPath, date.Now(r).UTC(), "%"+mediaPath+"%")
	}
	if db.IsNotFound(err) || errors.Is(err, fs.ErrNotExist) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.DiskFile(storage.Use("local"), "blog-media/"+filename).
		WithHeader("X-Content-Type-Options", "nosniff").WithHeader("Cache-Control", "private, no-store")
}
