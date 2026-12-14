package migrations

import (
	"context"

	"go.laravel.com/db"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_portfolio_content", Run: createContent},
}

func createContent(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE portfolio_content (
			id smallint PRIMARY KEY CHECK (id = 1),
			draft text NOT NULL DEFAULT '',
			published text NOT NULL DEFAULT '',
			version bigint NOT NULL DEFAULT 1
		);
		INSERT INTO portfolio_content (id) VALUES (1);
	`)
	return err
}
