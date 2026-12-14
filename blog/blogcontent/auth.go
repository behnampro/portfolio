package blogcontent

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func LoginPage(r *web.Request) *web.Response {
	if auth.Check(r) {
		return web.Redirect(SitePath(r, "/admin"))
	}
	return adminView(r, "Sign in", "blog.login", nil)
}

type loginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)), rule.Field(&f.Password, rule.Required, rule.Max(72)))
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[loginForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect(SitePath(r, "/admin")).WithStatus(http.StatusSeeOther)
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect(SitePath(r, "/login")).WithStatus(http.StatusSeeOther)
}
