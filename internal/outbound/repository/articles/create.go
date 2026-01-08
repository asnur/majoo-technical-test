package articles

import (
	"context"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	"gorm.io/gorm"
)

func (r *repository) Create(ctx context.Context, orm *gorm.DB, article obModel.Articles) (*obModel.Articles, error) {

	tx := orm.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create article
	if err := tx.Omit("Tags").Create(&article).Error; err != nil {
		r.resource.Logger.Errorf("[Create] repository articles create error: %s", err.Error())
		tx.Rollback()
		return nil, err
	}

	// Create tags if any
	if len(article.Tags) > 0 {
		// Reset tags ID to ensure auto-increment works properly
		for i := range article.Tags {
			article.Tags[i].ID = 0 // Reset ID to let database auto-generate
			article.Tags[i].ArticleID = article.ID
		}

		// Create tags individually to avoid primary key conflicts
		for i := range article.Tags {
			if err := tx.Create(&article.Tags[i]).Error; err != nil {
				r.resource.Logger.Errorf("[Create] repository articles create tag error: %s", err.Error())
				tx.Rollback()
				return nil, err
			}
		}
	}

	// Invalidate cache
	err := r.cache.Articles.Delete(ctx, "*")
	if err != nil {
		r.resource.Logger.Errorf("[Create] repository articles delete cache error: %s", err.Error())
	}

	tx.Commit()

	// Get the created article with preloaded data
	return r.Get(ctx, orm, obModel.Articles{ID: article.ID})
}

type ICreate interface {
	Create(ctx context.Context, orm *gorm.DB, article obModel.Articles) (*obModel.Articles, error)
}
