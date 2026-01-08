package article

import (
	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

type (
	ArticleCreateRequest struct {
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		AuthorID int64    `json:"author_id"`
		Tags     []string `json:"tags"`
	}

	ArticleCreateResponse struct {
		ID       int64    `json:"id"`
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		AuthorID int64    `json:"author_id"`
		Author   string   `json:"author"`
		Tags     []string `json:"tags"`
	}
)

func (r *ArticleCreateRequest) ToObModel() obModel.Articles {
	article := obModel.Articles{
		Title:    r.Title,
		Content:  r.Content,
		AuthorID: r.AuthorID,
	}

	// Convert tags
	for _, tagName := range r.Tags {
		article.Tags = append(article.Tags, obModel.Tags{
			Name: tagName,
		})
	}

	return article
}

func (r *ArticleCreateRequest) ToObModelUsers() obModel.Users {
	user := obModel.Users{
		ID: r.AuthorID,
	}
	return user
}

func ToArticleCreateResponse(article *obModel.Articles) ArticleCreateResponse {
	response := ArticleCreateResponse{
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
