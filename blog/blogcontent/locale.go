package blogcontent

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

type localePage struct {
	Locale       string
	Direction    string
	HomeURL      string
	ArchiveURL   string
	RSSURL       string
	PortfolioURL string
	EnglishURL   string
	PersianURL   string
}

var persianDigits = strings.NewReplacer(
	"0", "۰", "1", "۱", "2", "۲", "3", "۳", "4", "۴",
	"5", "۵", "6", "۶", "7", "۷", "8", "۸", "9", "۹",
)

func localNumber(language string, number int) string {
	value := strconv.Itoa(number)
	if language == "fa" {
		return persianDigits.Replace(value)
	}
	return value
}

func LocaleView(r *web.Request, next web.Next) *web.Response {
	return next(view.Share(r, "blogLocale", newLocalePage(r, "en")))
}

func newLocalePage(r *web.Request, language string) localePage {
	loc := localePage{
		Locale: language, Direction: "ltr",
		HomeURL: SitePath(r, "/"+language), ArchiveURL: SitePath(r, "/"+language+"/articles"),
		RSSURL: SitePath(r, "/"+language+"/rss.xml"), PortfolioURL: "https://behnaam.pro/",
		EnglishURL: SitePath(r, "/en"), PersianURL: SitePath(r, "/fa"),
	}
	cfg := config.From(r)
	if cfg.App.Env == config.Local {
		loc.PortfolioURL = "http://127.0.0.1:8000/"
	} else if MountPath(cfg.App.URL) != "" {
		if base, err := url.Parse(cfg.App.URL); err == nil && base.IsAbs() && base.Host != "" {
			loc.PortfolioURL = (&url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/"}).String()
		}
	}
	if language == "fa" {
		loc.Direction = "rtl"
	}
	return loc
}

func localeLinks(english, persian string) []head.Link {
	return []head.Link{
		{Rel: "alternate", Href: english, Hreflang: "en"},
		{Rel: "alternate", Href: persian, Hreflang: "fa"},
		{Rel: "alternate", Href: english, Hreflang: "x-default"},
	}
}

func localizedText(language, english, persian string) string {
	if language == "fa" {
		return persian
	}
	return english
}

func languageMetadata(language string) map[string]string {
	return map[string]string{"og:locale": localizedText(language, "en_US", "fa_IR")}
}

func englishURL(r *web.Request, target string) *web.Response {
	url := SitePath(r, "/en"+target)
	if r.URL.RawQuery != "" {
		url += "?" + r.URL.RawQuery
	}
	return web.Redirect(url).WithStatus(http.StatusMovedPermanently)
}

func LegacyIndex(r *web.Request) *web.Response {
	target := strings.TrimPrefix(r.URL.EscapedPath(), mountFrom(r))
	return englishURL(r, strings.TrimSuffix(target, "/"))
}

func LegacyArticle(r *web.Request) *web.Response {
	post, err := PublishedPost(r, "", r.PathValue("slug"), date.Now(r).UTC())
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(SitePath(r, post.URL())).WithStatus(http.StatusMovedPermanently)
}

func LegacyTaxonomy(section, parameter string) web.Handler {
	return func(r *web.Request) *web.Response {
		slug := r.PathValue(parameter)
		now := date.Now(r).UTC()
		for _, language := range []string{"en", "fa"} {
			categories, tags, err := Topics(r, language, now)
			if err != nil {
				return web.Fail(err)
			}
			topics := categories
			if section == "tags" {
				topics = tags
			}
			if topicName(topics, slug) != "" {
				target := SitePath(r, "/"+language+"/"+section+"/"+url.PathEscape(slug))
				if r.URL.RawQuery != "" {
					target += "?" + r.URL.RawQuery
				}
				return web.Redirect(target).WithStatus(http.StatusMovedPermanently)
			}
		}
		return web.Abort(http.StatusNotFound)
	}
}
