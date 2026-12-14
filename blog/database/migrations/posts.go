package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBlogTables(ctx context.Context) error {
	if err := schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(120)
		table.String("title").Length(200)
		table.Text("excerpt")
		table.Text("body")
		table.String("language").Length(2)
		table.String("category").Length(80)
		table.String("category_slug").Length(120)
		table.String("cover").Length(255)
		table.String("cover_alt").Length(250)
		table.String("status").Length(12)
		table.Timestamp("published_at").Nullable()
		table.Timestamp("updated_at")
		table.Integer("version")
		table.Index("status", "published_at")
		table.Index("category_slug")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "post_slugs", func(table *schema.Blueprint) {
		table.String("slug").Length(120).Primary()
		table.ForeignID("post_id").References("posts").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "post_tags", func(table *schema.Blueprint) {
		table.ForeignID("post_id").References("posts").CascadeOnDelete()
		table.String("slug").Length(120)
		table.String("name").Length(80)
		table.Primary("post_id", "slug")
		table.Index("slug")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "post_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("post_id").References("posts").CascadeOnDelete()
		table.Integer("version")
		table.JSON("content")
		table.Timestamp("created_at")
		table.Unique("post_id", "version")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "blog_media", func(table *schema.Blueprint) {
		table.ID()
		table.String("path").Length(255).Unique()
		table.String("alt").Length(250)
		table.Timestamp("created_at")
	})
}
