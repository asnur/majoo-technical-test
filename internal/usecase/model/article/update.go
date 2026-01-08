package article

import (
	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

type (
	ArticleUpdateRequest struct {
		ID      int64    `path:"id" `
		Title   string   `json:"title"`
		Content string   `json:"content"`
		Tags    []string `json:"tags"`
	}

	ArticleUpdateResponse struct {
		ID       int64    `json:"id"`
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		AuthorID int64    `json:"author_id"`
		Author   string   `json:"author"`
		Tags     []string `json:"tags"`
	}
)

func (r *ArticleUpdateRequest) ToObModel() obModel.Articles {
	article := obModel.Articles{
		Title:   r.Title,
		Content: r.Content,
	}

	// Convert tags
	for _, tagName := range r.Tags {
		article.Tags = append(article.Tags, obModel.Tags{
			Name: tagName,
		})
	}

	return article
}

func ToArticleUpdateResponse(article *obModel.Articles) ArticleUpdateResponse {
	response := ArticleUpdateResponse{
		ID:       article.ID,
		Title:    article.Title,
		Content:  article.Content,
		AuthorID: article.AuthorID,
		Author:   article.Author.Username,
	}

	// Convert tags
	for _, tag := range article.Tags {
		response.Tags = append(response.Tags, tag.Name)
	}

	return response
}
