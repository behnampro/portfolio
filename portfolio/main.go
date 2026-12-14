package main

import (
	"strings"

	"app/database/migrations"
	"app/internal/portfolio"
	"app/resources"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/routing"
)

func options() laravel.Options {
	var blogURL string
	var proxies []string
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			defaultBlogURL := "https://behnaam.pro/blog"
			if cfg.App.Env == config.Local {
				defaultBlogURL = "http://127.0.0.1:8001"
			}
			blogURL = env.String("BLOG_URL", defaultBlogURL)
			proxies = strings.FieldsFunc(env.String("TRUSTED_PROXIES", ""), func(r rune) bool {
				return r == ',' || r == ' '
			})
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			portfolio.Routes(route, blogURL)
		}},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[portfolio.User]{})
			m.Proxies = proxies
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Commands:   []laravel.Command{&portfolio.CreateOwner{}, &portfolio.Import{Seed: linkedinDraft}},
	}
}

func main() {
	laravel.Run(options())
}
