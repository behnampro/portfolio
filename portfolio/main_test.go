package main

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
)

func TestDraftPreviewAndPublication(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" && os.Getenv("APP_ENV") == "testing" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run the PostgreSQL integration test")
	}

	t.Setenv("OWNER_PASSWORD", "testing-password-123")
	client := laraveltest.New(t, options(), laraveltest.Env(map[string]string{
		"DATABASE_URL": databaseURL,
	}), laraveltest.RefreshDatabase)
	client.Command("owner:create owner@example.test").AssertSuccessful()
	client.Command("portfolio:import").AssertSuccessful()
	client.Command("portfolio:import").AssertSuccessful()

	client.Get("/healthz").AssertOK()
	client.Get("/").AssertOK().AssertDontSee("Nexu")
	client.Get("/admin/preview").AssertRedirect("/login")
	client.Post("/login", url.Values{
		"email": {"owner@example.test"}, "password": {"testing-password-123"},
	}).AssertRedirect("/admin")
	client.Get("/admin").AssertOK().AssertSee("Portfolio editor")
	client.Get("/admin/preview").AssertOK().AssertSee("Nexu")

	client.Post("/admin", url.Values{
		"action": {"save"}, "version": {"2"},
		"content": {strings.Replace(linkedinDraft, "Software Engineer", "Distributed Systems Engineer", 1)},
	}).AssertRedirect("/admin")
	client.Post("/admin", url.Values{
		"action": {"publish"}, "version": {"2"},
	}).AssertStatus(http.StatusConflict)
	client.Get("/").AssertOK().AssertDontSee("Nexu")
	client.Post("/admin", url.Values{
		"action": {"publish"}, "version": {"3"},
	}).AssertRedirect("/admin")
	client.Get("/").AssertOK().AssertSee("Nexu").AssertSee("Distributed Systems Engineer")
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/admin").AssertRedirect("/login")
}
