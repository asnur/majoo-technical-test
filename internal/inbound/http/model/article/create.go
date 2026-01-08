package article

import (
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
)

type (
	CreateRequest struct {
		Title   string   `json:"title" validate:"required,min=1,max=255"`
		Content string   `json:"content" validate:"required,min=1"`
		Tags    []string `json:"tags"`
	}
)

func (r *CreateRequest) ToUcModel(authorID int64) ucModel.ArticleCreateRequest {
	return ucModel.ArticleCreateRequest{
		Title:    r.Title,
		Content:  r.Content,
		AuthorID: authorID,
		Tags:     r.Tags,
	}
}
