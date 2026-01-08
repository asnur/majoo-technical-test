package article

import (
	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

type (
	ArticleDeleteRequest struct {
		ID int64 `json:"id"`
	}

	ArticleDeleteResponse struct {
		Message string `json:"message"`
		ID      int64  `json:"id"`
	}
)

func (r *ArticleDeleteRequest) ToObModel() obModel.Articles {
	return obModel.Articles{
		ID: r.ID,
	}
}

func ToArticleDeleteResponse(id int64) ArticleDeleteResponse {
	return ArticleDeleteResponse{
		Message: "Article deleted successfully",
		ID:      id,
	}
}
