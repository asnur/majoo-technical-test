package article

import (
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
)

type (
	UpdateRequest struct {
		ID      int64    `path:"id" validate:"required"`
		Title   string   `json:"title" validate:"max=255"`
		Content string   `json:"content"`
		Tags    []string `json:"tags"`
	}

	UpdateResponse struct {
		ID       int64    `json:"id"`
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		AuthorID int64    `json:"author_id"`
		Author   string   `json:"author"`
		Tags     []string `json:"tags"`
	}
)

func (r *UpdateRequest) ToUcModel() ucModel.ArticleUpdateRequest {
	return ucModel.ArticleUpdateRequest{
		ID:      r.ID,
		Title:   r.Title,
		Content: r.Content,
		Tags:    r.Tags,
	}
}

func ToUpdateResponse(resp *ucModel.ArticleUpdateResponse) UpdateResponse {
	return UpdateResponse{
		ID:       resp.ID,
		Title:    resp.Title,
		Content:  resp.Content,
		AuthorID: resp.AuthorID,
		Author:   resp.Author,
		Tags:     resp.Tags,
	}
}
