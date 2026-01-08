package article

import (
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
)

type (
	ArticleDeleteRequest struct {
		ID int64 `json:"id"`
	}
)

func (r *ArticleDeleteRequest) ToUcModel() ucModel.ArticleDeleteRequest {
	return ucModel.ArticleDeleteRequest{
		ID: r.ID,
	}
}

