package articles

import (
	"context"
	"errors"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"gorm.io/gorm"
)

func (u *usecase) Get(ctx context.Context, req ucModel.ArticleGetRequest) (ucModel.ArticleGetResponse, error) {
	var (
		response ucModel.ArticleGetResponse
		orm      = u.resource.Postgresql.DB
	)

	article, err := u.outbound.Repository.Articles.Get(ctx, orm, req.ToObModel())
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ucModel.ArticleGetResponse{}, pkgErr.ErrArticleNotFound
		}
		u.resource.Logger.Errorf("[Get] usecase article get error: %s", err.Error())
		return ucModel.ArticleGetResponse{}, err
	}

	response = ucModel.ToArticleGetResponse(article)
	return response, nil
}

func (u *usecase) GetAll(ctx context.Context, req ucModel.ArticleGetListRequest) (ucModel.ArticleListResponse, error) {
	var (
		response ucModel.ArticleListResponse
		orm      = u.resource.Postgresql.DB
	)

	// Set default limit if not provided
	if req.Limit == 0 {
		req.Limit = 10
	}

	articles, err := u.outbound.Repository.Articles.GetAll(ctx, orm, req.Limit, req.Offset)
	if err != nil {
		u.resource.Logger.Errorf("[GetAll] usecase article get all error: %s", err.Error())
		return ucModel.ArticleListResponse{}, err
	}

	response = ucModel.ToArticleListResponse(articles)
	return response, nil
}

func (u *usecase) GetByAuthor(ctx context.Context, req ucModel.ArticleGetListRequest) (ucModel.ArticleListResponse, error) {
	var (
		response ucModel.ArticleListResponse
		orm      = u.resource.Postgresql.DB
	)

	// Set default limit if not provided
	if req.Limit == 0 {
		req.Limit = 10
	}

	// Check if author exists (using user model for query)
	_, err := u.outbound.Repository.Users.Get(ctx, orm, obModel.Users{ID: req.AuthorID})
	if err != nil {
		u.resource.Logger.Errorf("[GetByAuthor] usecase article get by author get user error: %s", err.Error())
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ucModel.ArticleListResponse{}, pkgErr.ErrUserNotFound
		}
		return ucModel.ArticleListResponse{}, err
	}

	articles, err := u.outbound.Repository.Articles.GetByAuthor(ctx, orm, req.AuthorID, req.Limit, req.Offset)
	if err != nil {
		u.resource.Logger.Errorf("[GetByAuthor] usecase article get by author error: %s", err.Error())
		return ucModel.ArticleListResponse{}, err
	}

	response = ucModel.ToArticleListResponse(articles)
	return response, nil
}

type IGet interface {
	Get(ctx context.Context, req ucModel.ArticleGetRequest) (ucModel.ArticleGetResponse, error)
	GetAll(ctx context.Context, req ucModel.ArticleGetListRequest) (ucModel.ArticleListResponse, error)
	GetByAuthor(ctx context.Context, req ucModel.ArticleGetListRequest) (ucModel.ArticleListResponse, error)
}
