package articles

import (
	"context"
	"fmt"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	"gorm.io/gorm"
)

type (
	IGet interface {
		Get(ctx context.Context, orm *gorm.DB, req obModel.Articles) (*obModel.Articles, error)
		GetAll(ctx context.Context, orm *gorm.DB, limit, offset int) ([]obModel.Articles, error)
		GetByAuthor(ctx context.Context, orm *gorm.DB, authorID int64, limit, offset int) ([]obModel.Articles, error)
	}
)

func (r *repository) Get(ctx context.Context, orm *gorm.DB, req obModel.Articles) (*obModel.Articles, error) {
	var article obModel.Articles

	// Check cache first
	cacheArticle, err := r.cache.Articles.Get(ctx, req.ID)
	if err == nil {
		r.resource.Logger.Infof("Cache hit for article ID: %d", req.ID)
		return cacheArticle, nil
	}

	// Get from database
	db := orm.WithContext(ctx)

	if err := db.Preload("Author").Preload("Tags").First(&article, req.ID).Error; err != nil {
		r.resource.Logger.Errorf("[Get] repository articles get error: %s", err.Error())
		if err == gorm.ErrRecordNotFound {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	// Set to cache
	err = r.cache.Articles.Set(ctx, &article)
	if err != nil {
		r.resource.Logger.Errorf("[Get] repository articles set cache error: %s", err.Error())
	}

	return &article, nil
}

func (r *repository) GetAll(ctx context.Context, orm *gorm.DB, limit, offset int) ([]obModel.Articles, error) {
	var articles []obModel.Articles

	// Check cache first
	identifier := fmt.Sprintf("limit:%d:offset:%d", limit, offset)
	cachedArticles, err := r.cache.Articles.GetList(ctx, identifier)
	if err == nil {
		r.resource.Logger.Infof("Cache hit for articles list with %s", identifier)
		return cachedArticles, nil
	}

	// Get from database
	db := orm.WithContext(ctx)

	query := db.Preload("Author").Preload("Tags")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&articles).Error; err != nil {
		r.resource.Logger.Errorf("[GetAll] repository articles get all error: %s", err.Error())
		return nil, err
	}

	// Set to cache
	err = r.cache.Articles.SetList(ctx, identifier, articles)
	if err != nil {
		r.resource.Logger.Errorf("[GetAll] repository articles set list cache error: %s", err.Error())
	}

	return articles, nil
}

func (r *repository) GetByAuthor(ctx context.Context, orm *gorm.DB, authorID int64, limit, offset int) ([]obModel.Articles, error) {
	var articles []obModel.Articles

	// Check cache first
	identifier := fmt.Sprintf("author:%d:limit:%d:offset:%d", authorID, limit, offset)
	cachedArticles, err := r.cache.Articles.GetList(ctx, identifier)
	if err == nil {
		r.resource.Logger.Infof("Cache hit for articles by author ID: %d with %s", authorID, identifier)
		return cachedArticles, nil
	}

	// Get from database
	db := orm.WithContext(ctx)

	query := db.Where("author_id = ?", authorID).Preload("Author").Preload("Tags")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&articles).Error; err != nil {
		r.resource.Logger.Errorf("[GetByAuthor] repository articles get by author error: %s", err.Error())
		return nil, err
	}

	// Set to cache
	err = r.cache.Articles.SetList(ctx, identifier, articles)
	if err != nil {
		r.resource.Logger.Errorf("[GetByAuthor] repository articles set list cache error: %s", err.Error())
	}

	return articles, nil
}
