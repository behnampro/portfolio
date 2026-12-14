package blogcontent

import (
	"encoding/xml"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

const siteName = "Behnam Mirzaei · Engineering Notes"
const description = "Notes on backend engineering, distributed systems, and building software that lasts."
const siteNameFA = "بهنام میرزایی · یادداشت‌های مهندسی"
const descriptionFA = "یادداشت‌هایی درباره مهندسی بک‌اند، سیستم‌های توزیع‌شده و ساخت نرم‌افزار قابل اتکا."
const pageSize = 9

type listPage struct {
	localePage
	Title      string
	Home       bool
	Query      string
	SearchPath string
	Posts      []Post
	Categories []Topic
	Tags       []Topic
	Previous   string
	Next       string
}

func Index(language string) web.Handler {
	return func(r *web.Request) *web.Response { return index(r, language) }
}

func index(r *web.Request, language string) *web.Response {
	now := date.Now(r).UTC()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) > 150 {
		return web.Abort(http.StatusBadRequest)
	}
	category, tag := r.PathValue("category"), r.PathValue("tag")
	page, ok := pageNumber(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	categories, tags, err := Topics(r, language, now)
	if err != nil {
		return web.Fail(err)
	}
	var pageTitle string
	if category != "" {
		pageTitle = topicName(categories, category)
	} else if tag != "" {
		pageTitle = topicName(tags, tag)
	} else {
		pageTitle = localizedText(language, "All articles", "همهٔ نوشته‌ها")
	}
	if pageTitle == "" {
		return web.Abort(http.StatusNotFound)
	}
	posts, err := List(r, now, Filters{Query: q, Language: language, Category: category, Tag: tag, Limit: pageSize + 1, Offset: (page - 1) * pageSize})
	if err != nil {
		return web.Fail(err)
	}
	if page > 1 && len(posts) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	locale := newLocalePage(r, language)
	data := listPage{localePage: locale, Title: pageTitle, Home: r.URL.Path == locale.HomeURL && q == "" && page == 1, Query: q,
		SearchPath: r.URL.EscapedPath(), Posts: posts, Categories: categories, Tags: tags}
	if q != "" {
		data.Title = localizedText(language, "Search results", "نتایج جست‌وجو")
	}
	if page > 1 {
		data.Previous = listingURL(r, q, page-1)
	}
	if len(posts) > pageSize {
		data.Posts = posts[:pageSize]
		data.Next = listingURL(r, q, page+1)
	}
	canonical := absolute(r, strings.TrimPrefix(listingURL(r, "", page), mountFrom(r)))
	metadata := head.Head{
		Title: data.Title, Description: localizedText(language, description, descriptionFA), Canonical: head.CanonicalURL(canonical), Type: "website",
		SiteName: localizedText(language, siteName, siteNameFA), Meta: languageMetadata(language),
		TitleTemplate: localizedText(language, "%s · Engineering Notes", "%s · یادداشت‌های مهندسی"),
	}
	if data.Home {
		metadata.Title = metadata.SiteName
		metadata.TitleTemplate = "%s"
		metadata.Links = localeLinks(absolute(r, "/en"), absolute(r, "/fa"))
	}
	if r.URL.Path == locale.ArchiveURL && q == "" && page == 1 {
		metadata.Links = localeLinks(absolute(r, "/en/articles"), absolute(r, "/fa/articles"))
		data.EnglishURL = SitePath(r, "/en/articles")
		data.PersianURL = SitePath(r, "/fa/articles")
	}
	if q != "" {
		metadata.Robots = "noindex, follow"
	}
	head.Merge(r, metadata)
	return viewResponse(r, data.localePage, "blog.index", data)
}

func topicName(topics []Topic, slug string) string {
	for _, topic := range topics {
		if topic.Slug == slug {
			return topic.Name
		}
	}
	return ""
}

func pageNumber(r *web.Request) (int64, bool) {
	value := r.URL.Query().Get("page")
	if value == "" {
		return 1, true
	}
	page, err := strconv.ParseInt(value, 10, 64)
	return page, err == nil && page > 0 && page <= 100000
}

func listingURL(r *web.Request, query string, page int64) string {
	params := url.Values{}
	if query != "" {
		params.Set("q", query)
	}
	if page > 1 {
		params.Set("page", strconv.FormatInt(page, 10))
	}
	next := url.URL{Path: r.URL.Path, RawQuery: params.Encode()}
	return next.String()
}

type articlePage struct {
	localePage
	Post     Post
	Markup   template.HTML
	Headings []Heading
	Related  []Post
	Preview  bool
}

func Show(language string) web.Handler {
	return func(r *web.Request) *web.Response { return show(r, language) }
}

func show(r *web.Request, language string) *web.Response {
	now := date.Now(r).UTC()
	slug := r.PathValue("slug")
	post, err := PublishedPost(r, language, slug, now)
	if err != nil {
		return web.Fail(err)
	}
	if slug != post.Slug || language != post.Language {
		return web.Redirect(SitePath(r, post.URL())).WithStatus(http.StatusMovedPermanently)
	}
	var related []Post
	if post.CategorySlug != "" {
		posts, err := List(r, now, Filters{Language: language, Category: post.CategorySlug, Limit: 4})
		if err != nil {
			return web.Fail(err)
		}
		for _, candidate := range posts {
			if candidate.ID != post.ID && len(related) < 3 {
				related = append(related, candidate)
			}
		}
	}
	locale := newLocalePage(r, language)
	if language == "en" {
		locale.EnglishURL = SitePath(r, post.URL())
	} else {
		locale.PersianURL = SitePath(r, post.URL())
	}
	metadata := head.Head{
		Title: post.Title, Description: post.Excerpt, Canonical: head.CanonicalURL(absolute(r, post.URL())), Type: "article",
		SiteName: localizedText(language, siteName, siteNameFA), Meta: languageMetadata(language), TwitterCard: "summary",
		TitleTemplate: localizedText(language, "%s · Engineering Notes", "%s · یادداشت‌های مهندسی"),
	}
	metadata.Meta["article:published_time"] = post.PublishedAt.UTC().Format(time.RFC3339)
	translation, err := publishedTranslation(r, post.ID, now)
	if err == nil {
		english, persian := post, translation
		if language == "fa" {
			english, persian = translation, post
		}
		locale.EnglishURL, locale.PersianURL = SitePath(r, english.URL()), SitePath(r, persian.URL())
		metadata.Links = localeLinks(absolute(r, english.URL()), absolute(r, persian.URL()))
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if post.Cover != "" {
		metadata.Images = []head.Image{{URL: absolute(r, post.Cover), Alt: post.CoverAlt}}
		metadata.TwitterCard = "summary_large_image"
	}
	head.Merge(r, metadata)
	return renderArticle(r, locale, post, related, false)
}

func renderArticle(r *web.Request, locale localePage, post Post, related []Post, preview bool) *web.Response {
	markup, headings, err := RenderMarkdown(post.Body, mountFrom(r))
	if err != nil {
		return web.Fail(err)
	}
	response := viewResponse(r, locale, "blog.article", articlePage{localePage: locale, Post: post, Markup: markup, Headings: headings, Related: related, Preview: preview})
	if preview {
		response.WithHeader("Cache-Control", "no-store")
	}
	return response
}

func viewResponse(r *web.Request, locale localePage, name string, data any) *web.Response {
	markup, err := view.Render(view.Share(r, "blogLocale", locale), name, data)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(markup)).WithHeader("Content-Language", locale.Locale)
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Items       []rssItem `xml:"item"`
}

type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

func RSS(language string) web.Handler {
	return func(r *web.Request) *web.Response { return rss(r, language) }
}

func rss(r *web.Request, language string) *web.Response {
	posts, err := List(r, date.Now(r).UTC(), Filters{Language: language, Limit: 25})
	if err != nil {
		return web.Fail(err)
	}
	channel := rssChannel{
		Title: localizedText(language, siteName, siteNameFA), Link: absolute(r, "/"+language),
		Description: localizedText(language, description, descriptionFA), Language: language,
	}
	for _, post := range posts {
		link := absolute(r, post.URL())
		channel.Items = append(channel.Items, rssItem{
			Title: post.Title, Link: link, GUID: link, Description: post.Excerpt, PubDate: post.PublishedAt.UTC().Format(time.RFC1123Z),
		})
	}
	return xmlResponse(rssDocument{Version: "2.0", Channel: channel}, "application/rss+xml; charset=utf-8")
}

type sitemapURL struct {
	Location string `xml:"loc"`
	Modified string `xml:"lastmod,omitempty"`
}

type sitemapDocument struct {
	XMLName xml.Name     `xml:"urlset"`
	NS      string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func Sitemap(r *web.Request) *web.Response {
	posts, err := db.Select[Post](r, `select p.slug, p.language, p.updated_at from posts p where `+visible+
		` order by p.published_at desc, p.id desc limit 49996`, date.Now(r).UTC())
	if err != nil {
		return web.Fail(err)
	}
	urls := []sitemapURL{{Location: absolute(r, "/en")}, {Location: absolute(r, "/en/articles")},
		{Location: absolute(r, "/fa")}, {Location: absolute(r, "/fa/articles")}}
	for _, post := range posts {
		urls = append(urls, sitemapURL{Location: absolute(r, post.URL()), Modified: post.UpdatedAt.UTC().Format(time.DateOnly)})
	}
	return xmlResponse(sitemapDocument{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: urls}, "application/xml; charset=utf-8")
}

func xmlResponse(document any, contentType string) *web.Response {
	payload, err := xml.MarshalIndent(document, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml.Header+string(payload)).WithHeader("Content-Type", contentType)
}

func Robots(r *web.Request) *web.Response {
	return web.Text("User-agent: *\nDisallow: " + SitePath(r, "/admin") + "\nSitemap: " + absolute(r, "/sitemap.xml") + "\n")
}

func Health(r *web.Request) *web.Response {
	if _, err := db.SelectOne[int](r, `select coalesce((select 1 from posts limit 1), 1)`); err != nil {
		return web.Text("unavailable").WithStatus(http.StatusServiceUnavailable)
	}
	return web.Text("ok")
}
