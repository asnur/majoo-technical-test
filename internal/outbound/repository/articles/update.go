package articles

import (
	"context"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	"gorm.io/gorm"
)

func (r *repository) Update(ctx context.Context, orm *gorm.DB, id int64, article obModel.Articles) (*obModel.Articles, error) {
	db := orm.WithContext(ctx)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Check if article exists
	existingArticle := &obModel.Articles{}
	if err := tx.First(existingArticle, id).Error; err != nil {
		r.resource.Logger.Errorf("[Update] repository articles find existing article error: %s", err.Error())
		tx.Rollback()
		if err == gorm.ErrRecordNotFound {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	// Update article
	article.ID = id
	if err := tx.Model(existingArticle).Omit("Tags").Updates(article).Error; err != nil {
		r.resource.Logger.Errorf("[Update] repository articles update error: %s", err.Error())
		tx.Rollback()
		return nil, err
	}

	// Delete existing tags and create new ones if provided
	if len(article.Tags) > 0 {
		// Delete existing tags
		if err := tx.Where("article_id = ?", id).Delete(&obModel.Tags{}).Error; err != nil {
			r.resource.Logger.Errorf("[Update] repository articles delete existing tags error: %s", err.Error())
			tx.Rollback()
			return nil, err
		}

		// Create new tags
		for i := range article.Tags {
			article.Tags[i].ID = 0 // Reset ID to let database auto-generate
			article.Tags[i].ArticleID = id
		}

		// Create tags individually to avoid primary key conflicts
		for i := range article.Tags {
			if err := tx.Create(&article.Tags[i]).Error; err != nil {
				r.resource.Logger.Errorf("[Update] repository articles create new tag error: %s", err.Error())
				tx.Rollback()
				return nil, err
			}
		}
	}

	// Invalidate cache for this article
	if err := r.cache.Articles.Delete(ctx, "*"); err != nil {
		r.resource.Logger.Errorf("[Update] repository articles delete cache error: %s", err.Error())
		// Not returning error since cache invalidation failure shouldn't block the update
	}

	tx.Commit()

	// Get the updated article with preloaded data
	return r.Get(ctx, orm, obModel.Articles{ID: id})
}

type IUpdate interface {
	Update(ctx context.Context, orm *gorm.DB, id int64, article obModel.Articles) (*obModel.Articles, error)
}
