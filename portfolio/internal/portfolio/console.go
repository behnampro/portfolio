package portfolio

import (
	"context"
	"errors"
	"net/mail"
	"os"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

type User struct {
	ID            int64
	Email         string
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }
func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

type CreateOwner struct{}

func (*CreateOwner) Name() string        { return "owner:create" }
func (*CreateOwner) Description() string { return "Create an owner for the portfolio admin" }
func (*CreateOwner) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "Owner email address", Required: true}}
}

func (*CreateOwner) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) != 1 {
		return errors.New("usage: app owner:create EMAIL")
	}
	email := strings.ToLower(strings.TrimSpace(c.Args[0]))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New("enter a valid email address")
	}
	password := os.Getenv("OWNER_PASSWORD")
	if len(password) < 12 || len(password) > 72 {
		return errors.New("set OWNER_PASSWORD to a password between 12 and 72 bytes")
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "INSERT INTO users (name, email, password, created_at, updated_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)", "Portfolio owner", email, hashed)
	if err != nil {
		return err
	}
	c.Line("Portfolio owner created.")
	return nil
}

type Import struct{ Seed string }

func (*Import) Name() string        { return "portfolio:import" }
func (*Import) Description() string { return "Import the LinkedIn résumé as a portfolio draft" }
func (i *Import) Run(ctx context.Context, c *console.Console) error {
	if _, err := decode(i.Seed); err != nil {
		return err
	}
	result, err := db.Exec(ctx, "UPDATE portfolio_content SET draft = ?, version = version + 1 WHERE id = 1 AND draft = ''", i.Seed)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		c.Line("The portfolio already has a draft.")
		return nil
	}
	c.Line("Imported LinkedIn content into the portfolio draft.")
	return nil
}
