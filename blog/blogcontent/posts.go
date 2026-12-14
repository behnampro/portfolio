package blogcontent

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/db"
)

const visible = "p.status = 'published' and p.published_at <= ?"

const fields = `p.id, p.slug, p.title, p.excerpt, p.body, p.language, p.category, p.category_slug,
	p.cover, p.cover_alt, p.status, p.published_at, p.updated_at, p.version`

type Post struct {
	ID            int64
	Slug          string
	Title         string
	Excerpt       string
	Body          string
	Language      string
	Category      string
	CategorySlug  string
	Cover         string
	CoverAlt      string
	Status        string
	PublishedAt   *time.Time
	UpdatedAt     time.Time
	Version       int
	Tags          []Topic `db:"-"`
	TranslationID int64   `db:"-"`
	asOf          time.Time
}

func (p Post) URL() string { return "/" + p.Language + "/articles/" + url.PathEscape(p.Slug) }
func (p Post) CategoryURL() string {
	return "/" + p.Language + "/categories/" + url.PathEscape(p.CategorySlug)
}

func (p Post) RTL() bool { return p.Language == "fa" }

func (p Post) Direction() string {
	if p.RTL() {
		return "rtl"
	}
	return "ltr"
}

func (p Post) Date() string {
	if p.PublishedAt == nil {
		return ""
	}
	published := p.PublishedAt.UTC()
	if !p.RTL() {
		return published.Format("Jan 2, 2006")
	}
	months := [...]string{
		"ژانویه", "فوریه", "مارس", "آوریل", "مه", "ژوئن",
		"ژوئیه", "اوت", "سپتامبر", "اکتبر", "نوامبر", "دسامبر",
	}
	return localNumber(p.Language, published.Day()) + " " + months[published.Month()-1] + " " + localNumber(p.Language, published.Year())
}

func (p Post) Schedule() string {
	if p.PublishedAt == nil {
		return ""
	}
	return p.PublishedAt.UTC().Format("2006-01-02T15:04")
}

func (p Post) TagsInput() string {
	var names []string
	for _, tag := range p.Tags {
		names = append(names, tag.Name)
	}
	return strings.Join(names, ", ")
}

func (p Post) ReadMinutes() int         { return max(1, (len(strings.Fields(p.Body))+209)/210) }
func (p Post) LocalReadMinutes() string { return localNumber(p.Language, p.ReadMinutes()) }

func (p Post) StatusLabel() string {
	if p.Status == "published" && p.PublishedAt != nil && p.PublishedAt.After(p.asOf) {
		return "Scheduled"
	}
	switch p.Status {
	case "published":
		return "Published"
	case "archived":
		return "Archived"
	default:
		return "Draft"
	}
}

type Topic struct {
	Slug     string
	Name     string
	Language string `db:"-"`
}

func (t Topic) CategoryURL() string {
	return "/" + t.Language + "/categories/" + url.PathEscape(t.Slug)
}
func (t Topic) TagURL() string { return "/" + t.Language + "/tags/" + url.PathEscape(t.Slug) }

type Filters struct {
	Query    string
	Language string
	Category string
	Tag      string
	Limit    int64
	Offset   int64
}

func List(ctx context.Context, now time.Time, filters Filters) ([]Post, error) {
	query := `select ` + fields + ` from posts p where ` + visible
	args := []any{now}
	if filters.Language != "" {
		query += ` and p.language = ?`
		args = append(args, filters.Language)
	}
	if filters.Query != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(normalizePersian(filters.Query)) + "%"
		query += ` and (lower(replace(replace(p.title, 'ي', 'ی'), 'ك', 'ک')) like lower(?) escape '!'
			or lower(replace(replace(p.excerpt, 'ي', 'ی'), 'ك', 'ک')) like lower(?) escape '!'
			or lower(replace(replace(p.body, 'ي', 'ی'), 'ك', 'ک')) like lower(?) escape '!')`
		args = append(args, pattern, pattern, pattern)
	}
	if filters.Category != "" {
		query += ` and p.category_slug = ?`
		args = append(args, filters.Category)
	}
	if filters.Tag != "" {
		query += ` and exists (select 1 from post_tags t where t.post_id = p.id and t.slug = ?)`
		args = append(args, filters.Tag)
	}
	query += ` order by p.published_at desc, p.id desc limit ? offset ?`
	args = append(args, filters.Limit, filters.Offset)
	return db.Select[Post](ctx, query, args...)
}

func PublishedPost(ctx context.Context, language, slug string, now time.Time) (Post, error) {
	query := `select ` + fields + ` from posts p join post_slugs s on s.post_id = p.id where s.slug = ? and ` + visible
	args := []any{slug, now}
	if language != "" {
		query += ` and s.language = ?`
		args = append(args, language)
	}
	query += ` order by s.language, p.id limit 1`
	post, err := db.SelectOne[Post](ctx, query, args...)
	if err != nil {
		return Post{}, err
	}
	return withTags(ctx, post)
}

func Topics(ctx context.Context, language string, now time.Time) ([]Topic, []Topic, error) {
	categories, err := db.Select[Topic](ctx, `select p.category_slug as slug, min(p.category) as name
		from posts p where p.category_slug <> '' and `+visible+`
		and p.language = ? group by p.category_slug order by name`, now, language)
	if err != nil {
		return nil, nil, err
	}
	tags, err := db.Select[Topic](ctx, `select t.slug, min(t.name) as name from post_tags t
		join posts p on p.id = t.post_id where `+visible+` and p.language = ? group by t.slug order by name`, now, language)
	for i := range categories {
		categories[i].Language = language
	}
	for i := range tags {
		tags[i].Language = language
	}
	return categories, tags, err
}

func AdminPosts(ctx context.Context, now time.Time, limit, offset int64) ([]Post, error) {
	posts, err := db.Select[Post](ctx, `select `+fields+` from posts p order by p.updated_at desc, p.id desc limit ? offset ?`, limit, offset)
	for i := range posts {
		posts[i].asOf = now
	}
	return posts, err
}

func AdminPost(ctx context.Context, id int64) (Post, error) {
	post, err := db.SelectOne[Post](ctx, `select `+fields+` from posts p where p.id = ?`, id)
	if err != nil {
		return Post{}, err
	}
	post.TranslationID, err = translationID(ctx, id)
	if err != nil {
		return Post{}, err
	}
	return withTags(ctx, post)
}

func withTags(ctx context.Context, post Post) (Post, error) {
	tags, err := db.Select[Topic](ctx, `select slug, name from post_tags where post_id = ? order by name, slug`, post.ID)
	for i := range tags {
		tags[i].Language = post.Language
	}
	post.Tags = tags
	return post, err
}

var (
	ErrSlugTaken   = errors.New("article address is already in use")
	ErrStalePost   = errors.New("article was updated in another session")
	ErrTranslation = errors.New("choose an unpaired article in the other language")
)

type Revision struct {
	Version   int
	CreatedAt time.Time
	Content   db.JSON[EditableContent]
}

func (revision Revision) Date() string {
	return revision.CreatedAt.UTC().Format("Jan 2, 2006 15:04 UTC")
}

type EditableContent struct {
	Title    string
	Excerpt  string
	Body     string
	Category string
	Cover    string
	CoverAlt string
	Tags     []Topic
}

func Revisions(ctx context.Context, id int64) ([]Revision, error) {
	return db.Select[Revision](ctx, `select version, created_at from post_revisions where post_id = ? order by version desc limit 25`, id)
}

func Restore(ctx context.Context, postID int64, sourceVersion, expectedVersion int, now time.Time) error {
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		revision, err := db.SelectOne[Revision](ctx, `select content from post_revisions where post_id = ? and version = ?`, postID, sourceVersion)
		if err != nil {
			return err
		}
		post, err := AdminPost(ctx, postID)
		if err != nil {
			return err
		}
		content := revision.Content.V
		post.Title = content.Title
		post.Excerpt = content.Excerpt
		post.Body = content.Body
		post.Category = content.Category
		post.CategorySlug = Slug(post.Category)
		post.Cover = content.Cover
		post.CoverAlt = content.CoverAlt
		post.Tags = content.Tags
		post.Version = expectedVersion
		_, err = save(ctx, post, now)
		return err
	})
}

func Save(ctx context.Context, post Post, now time.Time) (int64, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (int64, error) {
		return save(ctx, post, now)
	})
}

func save(ctx context.Context, post Post, now time.Time) (int64, error) {
	data := db.Values{
		"slug": post.Slug, "title": post.Title, "excerpt": post.Excerpt, "body": post.Body,
		"language": post.Language, "category": post.Category, "category_slug": post.CategorySlug,
		"cover": post.Cover, "cover_alt": post.CoverAlt, "status": post.Status,
		"published_at": post.PublishedAt, "updated_at": now, "version": post.Version + 1,
	}
	if post.ID == 0 {
		var err error
		post.ID, err = db.Table("posts").InsertGetID(ctx, data)
		if err != nil {
			return 0, err
		}
	} else {
		updated, err := db.Table("posts").WhereEq("id", post.ID).WhereEq("version", post.Version).Update(ctx, data)
		if err != nil {
			return 0, err
		}
		if updated == 0 {
			return 0, ErrStalePost
		}
	}

	if err := saveTranslation(ctx, post); err != nil {
		return 0, err
	}
	_, err := db.Table("post_slugs").InsertOrIgnore(ctx, db.Values{"slug": post.Slug, "language": post.Language, "post_id": post.ID})
	if err != nil {
		return 0, err
	}
	owner, err := db.SelectOne[int64](ctx, `select post_id from post_slugs where slug = ? and language = ?`, post.Slug, post.Language)
	if err != nil {
		return 0, err
	}
	if owner != post.ID {
		return 0, ErrSlugTaken
	}

	if _, err := db.Table("post_tags").WhereEq("post_id", post.ID).Delete(ctx); err != nil {
		return 0, err
	}
	for _, tag := range post.Tags {
		if err := db.Table("post_tags").Insert(ctx, db.Values{"post_id": post.ID, "slug": tag.Slug, "name": tag.Name}); err != nil {
			return 0, err
		}
	}
	err = db.Table("post_revisions").Insert(ctx, db.Values{
		"post_id": post.ID, "version": post.Version + 1, "created_at": now,
		"content": db.NewJSON(EditableContent{
			Title: post.Title, Excerpt: post.Excerpt, Body: post.Body,
			Category: post.Category, Cover: post.Cover, CoverAlt: post.CoverAlt, Tags: post.Tags,
		}),
	})
	return post.ID, err
}

func normalizePersian(value string) string {
	return strings.NewReplacer("ي", "ی", "ك", "ک").Replace(value)
}

func Slug(value string) string {
	var slug strings.Builder
	pendingDash := false
	for _, character := range strings.ToLower(normalizePersian(value)) {
		if !unicode.IsLetter(character) && !unicode.IsNumber(character) {
			pendingDash = slug.Len() > 0
			continue
		}
		if pendingDash {
			slug.WriteByte('-')
			pendingDash = false
		}
		slug.WriteRune(character)
	}
	return slug.String()
}
