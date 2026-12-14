package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/session"
)

var All = []db.Migration{
	{Name: "2026_12_13_000001_create_users", Run: createUsers},
	{Name: "2026_12_13_000002_create_sessions", Run: session.CreateTable},
	{Name: "2026_12_13_000003_create_blog", Run: createBlogTables},
	{Name: "2026_12_13_000004_localize_blog", Run: localizeBlog},
}

func createUsers(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}
