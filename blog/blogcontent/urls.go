package blogcontent

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/config"
)

// MountPath returns the URL path where the blog is served, or an empty string at the root.
func MountPath(appURL string) string {
	base, err := url.Parse(appURL)
	if err != nil {
		return ""
	}
	return strings.TrimRight(base.Path, "/")
}

// SitePath adds the blog's configured base path to a blog route.
func SitePath(ctx context.Context, route string) string {
	return mountedPath(mountFrom(ctx), route)
}

func mountFrom(ctx context.Context) string {
	return MountPath(config.From(ctx).App.URL)
}

func mountedPath(mount, route string) string {
	if mount != "" && route == "/" {
		return mount
	}
	return mount + route
}

func absolute(ctx context.Context, route string) string {
	base := strings.TrimRight(config.From(ctx).App.URL, "/")
	if route == "/" && MountPath(base) != "" {
		return base
	}
	return base + route
}
