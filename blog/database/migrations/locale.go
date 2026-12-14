package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func localizeBlog(ctx context.Context) error {
	if err := schema.Alter(ctx, "post_slugs", func(table *schema.Blueprint) {
		table.String("language").Length(2).Default("en")
	}); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update post_slugs s set language = p.language from posts p where p.id = s.post_id`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `alter table post_slugs drop constraint post_slugs_pkey, add primary key (language, slug)`); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Index("language", "status", "published_at")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "post_translations", func(table *schema.Blueprint) {
		table.ForeignID("english_id").Unique().References("posts").CascadeOnDelete()
		table.ForeignID("persian_id").Unique().References("posts").CascadeOnDelete()
	})
}
