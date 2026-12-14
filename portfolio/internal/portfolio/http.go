package portfolio

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Routes(route *routing.Router, blogURL string) {
	route.Get("/healthz", health)
	route.Get("/", func(r *web.Request) *web.Response {
		return showPortfolio(r, blogURL, false)
	})
	route.Get("/login", loginPage).Name("login")
	route.Post("/login", login).Middleware(middleware.ThrottlePerMinute(10))
	route.Middleware(auth.Authenticate{}).Group(func(admin *routing.Router) {
		admin.Get("/admin", adminPage).Name("dashboard")
		admin.Post("/admin", changeDraft)
		admin.Get("/admin/preview", func(r *web.Request) *web.Response {
			return showPortfolio(r, blogURL, true)
		})
		admin.Post("/logout", logout)
	})
}

func health(r *web.Request) *web.Response {
	if _, err := db.SelectOne[int](r, "SELECT 1 FROM portfolio_content WHERE id = 1"); err != nil {
		return web.Text("unavailable").WithStatus(http.StatusServiceUnavailable)
	}
	return web.Text("ok")
}

type portfolioView struct {
	Content
	Preview bool
	BlogURL string
}

func showPortfolio(r *web.Request, blogURL string, preview bool) *web.Response {
	saved, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	raw := saved.Published
	if preview {
		raw = saved.Draft
	}
	if raw == "" {
		raw = defaultDraft
	}
	content, err := decode(raw)
	if err != nil {
		return web.Fail(err)
	}
	response := web.View("portfolio", portfolioView{Content: content, Preview: preview, BlogURL: blogURL})
	if preview {
		return private(response)
	}
	return response
}

func loginPage(_ *web.Request) *web.Response {
	return private(web.View("login", struct{ Error string }{}))
}

func login(r *web.Request) *web.Response {
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	password := r.PostFormValue("password")
	if email == "" || password == "" || len(email) > 254 || len(password) > 72 {
		return loginFailure()
	}
	user, err := auth.Validate[User](r, email, password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return loginFailure()
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin").WithStatus(http.StatusSeeOther)
}

func loginFailure() *web.Response {
	return private(web.View("login", struct{ Error string }{"The email or password is incorrect."}).
		WithStatus(http.StatusUnprocessableEntity))
}

func logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/login").WithStatus(http.StatusSeeOther)
}

type adminView struct {
	DraftJSON string
	Version   int64
	Message   string
	Error     string
}

func adminPage(r *web.Request) *web.Response {
	content, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	message, _ := r.Session().Get("message").(string)
	return renderAdmin(content, message, "", http.StatusOK)
}

func renderAdmin(content storedContent, message, errorMessage string, status int) *web.Response {
	raw := content.Draft
	if raw == "" {
		raw = defaultDraft
	}
	return private(web.View("admin", adminView{raw, content.Version, message, errorMessage}).WithStatus(status))
}

func changeDraft(r *web.Request) *web.Response {
	content, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	version, err := strconv.ParseInt(r.PostFormValue("version"), 10, 64)
	if err != nil || version != content.Version {
		return renderAdmin(content, "", "The draft changed. Review the latest draft and try again.", http.StatusConflict)
	}
	var result int64
	var message string
	switch r.PostFormValue("action") {
	case "save":
		raw := strings.TrimSpace(r.PostFormValue("content"))
		if len(raw) > 256*1024 {
			return renderAdmin(content, "", "The résumé exceeds 256 KB.", http.StatusRequestEntityTooLarge)
		}
		if _, err := decode(raw); err != nil {
			content.Draft = raw
			return renderAdmin(content, "", err.Error(), http.StatusUnprocessableEntity)
		}
		result, err = update(r, "UPDATE portfolio_content SET draft = ?, version = version + 1 WHERE id = 1 AND version = ?", raw, version)
		message = "Draft saved."
	case "publish":
		if content.Draft == "" {
			return renderAdmin(content, "", "Save a draft before publishing.", http.StatusUnprocessableEntity)
		}
		result, err = update(r, "UPDATE portfolio_content SET published = draft, version = version + 1 WHERE id = 1 AND version = ?", version)
		message = "Portfolio published."
	default:
		return renderAdmin(content, "", "Choose save or publish.", http.StatusUnprocessableEntity)
	}
	if err != nil {
		return web.Fail(err)
	}
	if result == 0 {
		current, err := load(r)
		if err != nil {
			return web.Fail(err)
		}
		return renderAdmin(current, "", "The draft changed. Review the latest draft and try again.", http.StatusConflict)
	}
	r.Session().Flash("message", message)
	return web.Redirect("/admin").WithStatus(http.StatusSeeOther)
}

func update(r *web.Request, query string, args ...any) (int64, error) {
	result, err := db.Exec(r, query, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func private(response *web.Response) *web.Response {
	return response.WithHeader("Cache-Control", "private, no-store")
}
