package articles

import (
	"context"
	"errors"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"gorm.io/gorm"
)

func (u *usecase) Update(ctx context.Context, req ucModel.ArticleUpdateRequest) (ucModel.ArticleUpdateResponse, error) {
	var (
		response ucModel.ArticleUpdateResponse
		orm      = u.resource.Postgresql.DB
	)

	// Check if article exists
	articleExist, err := u.outbound.Repository.Articles.Get(ctx, orm, obModel.Articles{ID: req.ID})
	if err != nil {
		u.resource.Logger.Errorf("[Update] usecase article update get error: %s", err.Error())
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response, pkgErr.ErrArticleNotFound
		}
		return response, err
	}

	if req.Content != "" {
		articleExist.Content = req.Content
	}

	if req.Title != "" {
		articleExist.Title = req.Title
	}

	if len(req.Tags) > 0 {
		// append tags
		var tags []obModel.Tags
		for _, tagName := range req.Tags {
			tags = append(tags, obModel.Tags{
				Name: tagName,
			})
		}
		articleExist.Tags = tags
	}

	// Update article
	article, err := u.outbound.Repository.Articles.Update(ctx, orm, req.ID, *articleExist)
	if err != nil {
		u.resource.Logger.Errorf("[Update] usecase article update error: %s", err.Error())
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response, pkgErr.ErrArticleNotFound
		}
		return response, err
	}

	response = ucModel.ToArticleUpdateResponse(article)
	return response, nil
}

type IUpdate interface {
	Update(ctx context.Context, req ucModel.ArticleUpdateRequest) (ucModel.ArticleUpdateResponse, error)
}
