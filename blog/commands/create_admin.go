package commands

import (
	"context"
	"errors"
	"net/mail"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

type CreateAdmin struct{}

func (*CreateAdmin) Name() string        { return "admin:create" }
func (*CreateAdmin) Description() string { return "Create an account for the blog admin panel" }

func (*CreateAdmin) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "name", Description: "Owner name for non-interactive creation"},
		{Name: "email", Description: "Owner email for non-interactive creation"},
	}
}

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, email, password, err := adminCredentials(ctx, c)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 255 {
		return errors.New("enter an owner name of 1 to 255 characters")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 {
		return errors.New("enter a valid email address")
	}
	if len([]rune(password)) < 12 || len(password) > 72 {
		return errors.New("use a password of at least 12 characters and at most 72 bytes")
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	now := date.Now(ctx).UTC()
	if err := db.Table("users").Insert(ctx, db.Values{
		"name": name, "email": email, "password": hashed, "created_at": now, "updated_at": now,
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return errors.New("an account with this email already exists")
		}
		return err
	}
	c.Success("Blog administrator created.")
	return nil
}

func adminCredentials(ctx context.Context, c *console.Console) (string, string, string, error) {
	if len(c.Args) != 0 {
		password := os.Getenv("OWNER_PASSWORD")
		if len(c.Args) != 2 || password == "" {
			return "", "", "", errors.New("pass both name and email and set OWNER_PASSWORD")
		}
		return c.Args[0], c.Args[1], password, nil
	}
	name, err := c.Ask(ctx, "Name", console.Required())
	if err != nil {
		return "", "", "", err
	}
	email, err := c.Ask(ctx, "Email", console.Required())
	if err != nil {
		return "", "", "", err
	}
	password, err := c.Secret(ctx, "Password (at least 12 characters)", console.Required())
	if err != nil {
		return "", "", "", err
	}
	repeated, err := c.Secret(ctx, "Confirm password", console.Required())
	if err != nil {
		return "", "", "", err
	}
	if repeated != password {
		return "", "", "", errors.New("passwords do not match")
	}
	return name, email, password, nil
}
