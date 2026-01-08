package articles

import (
	"context"
	"errors"

	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"gorm.io/gorm"
)

func (u *usecase) Create(ctx context.Context, req ucModel.ArticleCreateRequest) (ucModel.ArticleCreateResponse, error) {
	var (
		response ucModel.ArticleCreateResponse
		orm      = u.resource.Postgresql.DB
	)

	// Check if author exists
	_, err := u.outbound.Repository.Users.Get(ctx, orm, req.ToObModelUsers())
	if err != nil {
		u.resource.Logger.Errorf("[Create] usecase article create get author error: %s", err.Error())
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.ArticleCreateResponse{}, pkgErr.ErrUserNotFound
		}
		return ucModel.ArticleCreateResponse{}, err
	}

	// Create article
	article, err := u.outbound.Repository.Articles.Create(ctx, orm, req.ToObModel())
	if err != nil {
		u.resource.Logger.Errorf("[Create] usecase article create error: %s", err.Error())
		return ucModel.ArticleCreateResponse{}, err
	}

	response = ucModel.ToArticleCreateResponse(article)

	return response, nil
}

type ICreate interface {
	Create(ctx context.Context, req ucModel.ArticleCreateRequest) (ucModel.ArticleCreateResponse, error)
}
