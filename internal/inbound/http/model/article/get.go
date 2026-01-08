package article

import (
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
)

type (
	ArticleGetRequest struct {
		ID int64 `path:"id" validate:"required"`
	}

	ArticleGetListRequest struct {
		Limit int `query:"limit"`
		Page  int `query:"page"`
	}
)

func (r *ArticleGetRequest) ToUcModel() ucModel.ArticleGetRequest {
	return ucModel.ArticleGetRequest{
		ID: r.ID,
	}
}

func (r *ArticleGetListRequest) ToUcModel(authorID *int64) ucModel.ArticleGetListRequest {
	if authorID == nil {
		return ucModel.ArticleGetListRequest{
			Limit:  r.Limit,
			Offset: (r.Page - 1) * r.Limit,
		}
	}

	return ucModel.ArticleGetListRequest{
		AuthorID: *authorID,
		Limit:    r.Limit,
		Offset:   (r.Page - 1) * r.Limit,
	}
}
