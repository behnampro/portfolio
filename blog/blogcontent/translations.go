package blogcontent

import (
	"context"
	"time"

	"go.laravel.com/db"
)

func translationID(ctx context.Context, id int64) (int64, error) {
	counterpart, err := db.SelectOne[int64](ctx, `select case when english_id = ? then persian_id else english_id end
		from post_translations where english_id = ? or persian_id = ?`, id, id, id)
	if db.IsNotFound(err) {
		return 0, nil
	}
	return counterpart, err
}

func publishedTranslation(ctx context.Context, id int64, now time.Time) (Post, error) {
	return db.SelectOne[Post](ctx, `select `+fields+` from posts p
		join post_translations t on (t.english_id = ? and p.id = t.persian_id)
		or (t.persian_id = ? and p.id = t.english_id) where `+visible, id, id, now)
}

func translationChoices(ctx context.Context, id int64) ([]Post, error) {
	return db.Select[Post](ctx, `select p.id, p.title, p.language from posts p where p.id <> ? and not exists
		(select 1 from post_translations t
		 where (t.english_id = p.id and t.persian_id <> ?) or (t.persian_id = p.id and t.english_id <> ?))
		order by p.language, p.title, p.id`, id, id, id)
}

func saveTranslation(ctx context.Context, post Post) error {
	prior, err := translationID(ctx, post.ID)
	if err != nil {
		return err
	}
	if post.TranslationID != 0 {
		if post.ID == post.TranslationID {
			return ErrTranslation
		}
		language, err := db.SelectOne[string](ctx, `select language from posts where id = ? for update`, post.TranslationID)
		if db.IsNotFound(err) {
			return ErrTranslation
		}
		if err != nil {
			return err
		}
		if language == post.Language {
			return ErrTranslation
		}
	}
	if prior == post.TranslationID {
		return nil
	}
	if prior != 0 {
		if _, err := db.Exec(ctx, `delete from post_translations where english_id = ? or persian_id = ?`, post.ID, post.ID); err != nil {
			return err
		}
		if err := bumpTranslationVersion(ctx, prior); err != nil {
			return err
		}
	}
	if post.TranslationID == 0 {
		return nil
	}
	englishID, persianID := post.ID, post.TranslationID
	if post.Language == "fa" {
		englishID, persianID = persianID, englishID
	}
	err = db.Table("post_translations").Insert(ctx, db.Values{"english_id": englishID, "persian_id": persianID})
	if db.IsUniqueViolation(err) {
		return ErrTranslation
	}
	if err != nil {
		return err
	}
	return bumpTranslationVersion(ctx, post.TranslationID)
}

func bumpTranslationVersion(ctx context.Context, id int64) error {
	_, err := db.Exec(ctx, `update posts set version = version + 1 where id = ?`, id)
	return err
}
