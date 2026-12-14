package bootstrap

import (
	"context"
	"html/template"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/blogcontent"
	"app/commands"
	"app/database/migrations"
	"app/models"
	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	var trustedProxies []string
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.App.Name = env.String("APP_NAME", "Engineering Notes")
			if mount := blogcontent.MountPath(cfg.App.URL); mount != "" {
				cfg.Session.Path = mount
			}
			trustedProxies = strings.FieldsFunc(env.String("TRUSTED_PROXIES", ""), func(r rune) bool { return r == ',' || r == ' ' })
		},
		Routes: laravel.Routes{Web: routes.Web, Bare: routes.Assets, Health: "/up"},
		Views:  resources.Views,
		ViewFuncs: func(ctx context.Context) template.FuncMap {
			return template.FuncMap{"blogPath": func(route string) string { return blogcontent.SitePath(ctx, route) }}
		},
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Commands:   []laravel.Command{&commands.CreateAdmin{}},
		Head: head.Config{Defaults: head.Head{
			ThemeColors: []head.ThemeColor{{Color: "#f6f4ed"}},
		}},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Proxies = trustedProxies
			m.Replace(middleware.TrimStrings{Except: []string{"body"}})
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(blogcontent.LocaleView))
		},
	}
}
