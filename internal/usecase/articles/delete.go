package articles

import (
	"context"
	"errors"

	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"gorm.io/gorm"
)

func (u *usecase) Delete(ctx context.Context, req ucModel.ArticleDeleteRequest) (ucModel.ArticleDeleteResponse, error) {
	var (
		response ucModel.ArticleDeleteResponse
		orm      = u.resource.Postgresql.DB
	)

	// Check if article exists
	_, err := u.outbound.Repository.Articles.Get(ctx, orm, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[Delete] usecase article delete get error: %s", err.Error())
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.ArticleDeleteResponse{}, pkgErr.ErrArticleNotFound
		}
		u.resource.Logger.Errorf("[Delete] usecase article delete get error: %s", err.Error())
		return ucModel.ArticleDeleteResponse{}, err
	}

	// Delete article
	err = u.outbound.Repository.Articles.Delete(ctx, orm, req.ToObModel().ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.ArticleDeleteResponse{}, pkgErr.ErrArticleNotFound
		}
		u.resource.Logger.Errorf("[Delete] usecase article delete error: %s", err.Error())
		return ucModel.ArticleDeleteResponse{}, err
	}

	response = ucModel.ToArticleDeleteResponse(req.ID)
	return response, nil
}

type IDelete interface {
	Delete(ctx context.Context, req ucModel.ArticleDeleteRequest) (ucModel.ArticleDeleteResponse, error)
}
