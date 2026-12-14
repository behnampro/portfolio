package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/blogcontent"
)

func Web(route *routing.Router, cfg *config.Config) {
	if mount := blogcontent.MountPath(cfg.App.URL); mount != "" {
		route.Get("/healthz", blogcontent.Health)
		route = route.Prefix(mount)
	}
	route.Get("/", blogcontent.LegacyIndex)
	route.Get("/articles", blogcontent.LegacyIndex)
	route.Get("/articles/{slug}", blogcontent.LegacyArticle)
	route.Get("/categories/{category}", blogcontent.LegacyTaxonomy("categories", "category"))
	route.Get("/tags/{tag}", blogcontent.LegacyTaxonomy("tags", "tag"))
	route.Get("/rss.xml", blogcontent.LegacyIndex)
	for _, language := range []string{"en", "fa"} {
		localized := route.Prefix("/" + language)
		localized.Get("/", blogcontent.Index(language))
		localized.Get("/articles", blogcontent.Index(language))
		localized.Get("/articles/{slug}", blogcontent.Show(language))
		localized.Get("/categories/{category}", blogcontent.Index(language))
		localized.Get("/tags/{tag}", blogcontent.Index(language))
		localized.Get("/rss.xml", blogcontent.RSS(language))
	}
	route.Get("/sitemap.xml", blogcontent.Sitemap)
	route.Get("/robots.txt", blogcontent.Robots)
	route.Get("/healthz", blogcontent.Health)
	route.Get("/media/{name}", blogcontent.MediaImage)

	route.Get("/login", blogcontent.LoginPage).Name("login")
	route.Post("/login", blogcontent.Login).Middleware(middleware.ThrottlePerMinute(10))
	route.Post("/logout", blogcontent.Logout).Middleware(auth.Authenticate{})

	admin := route.Prefix("/admin").Middleware(auth.Authenticate{})
	admin.Get("/", blogcontent.AdminPage)
	admin.Get("/posts/new", blogcontent.Create)
	admin.Post("/posts", blogcontent.Store)
	admin.Get("/posts/{post}", blogcontent.Edit)
	admin.Post("/posts/{post}", blogcontent.Update)
	admin.Get("/posts/{post}/preview", blogcontent.Preview)
	admin.Post("/posts/{post}/revisions/{revision}", blogcontent.RestoreRevision)
	admin.Post("/markdown-preview", blogcontent.MarkdownPreview)
	admin.Get("/media", blogcontent.MediaLibrary)
	admin.Post("/media", blogcontent.UploadImage)
}

func Assets(route *routing.Router, cfg *config.Config) {
	if mount := blogcontent.MountPath(cfg.App.URL); mount != "" {
		route = route.Prefix(mount)
		for _, name := range []string{
			"blog.css",
			"blog-editor.js",
			"fonts/IBM-Plex-Mono-Regular.woff2",
			"fonts/IBM-Plex-Mono-SemiBold.woff2",
		} {
			route.Get("/"+name, func(*web.Request) *web.Response {
				return web.File("public/" + name)
			})
		}
	}
}
