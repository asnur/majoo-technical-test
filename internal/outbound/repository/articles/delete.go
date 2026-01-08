package articles

import (
	"context"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	"gorm.io/gorm"
)

func (r *repository) Delete(ctx context.Context, orm *gorm.DB, id int64) error {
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
		tx.Rollback()
		if err == gorm.ErrRecordNotFound {
			return gorm.ErrRecordNotFound
		}
		return err
	}

	// Delete tags first (foreign key constraint)
	if err := tx.Where("article_id = ?", id).Delete(&obModel.Tags{}).Error; err != nil {
		r.resource.Logger.Errorf("[Delete] repository articles delete tags error: %s", err.Error())
		tx.Rollback()
		return err
	}

	// Delete article
	if err := tx.Delete(existingArticle, id).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Invalidate cache
	err := r.cache.Articles.Delete(ctx, "*")
	if err != nil {
		r.resource.Logger.Errorf("[Delete] repository articles delete cache error: %s", err.Error())
	}

	tx.Commit()
	return nil
}

type IDelete interface {
	Delete(ctx context.Context, orm *gorm.DB, id int64) error
}
