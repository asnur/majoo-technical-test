package article

import (
	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

type (
	ArticleGetRequest struct {
		ID       int64
		AuthorID int64
	}

	ArticleGetListRequest struct {
		AuthorID int64
		Limit    int
		Offset   int
	}

	ArticleGetResponse struct {
		ID       int64    `json:"id"`
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		AuthorID int64    `json:"author_id"`
		Author   string   `json:"author"`
		Tags     []string `json:"tags"`
	}

	ArticleListResponse struct {
		Articles []ArticleGetResponse `json:"articles"`
		Total    int                  `json:"total"`
	}
)

func (r *ArticleGetRequest) ToObModel() obModel.Articles {
	article := obModel.Articles{
		ID: r.ID,
	}
	return article
}

func ToArticleGetResponse(article *obModel.Articles) ArticleGetResponse {
	response := ArticleGetResponse{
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

func ToArticleListResponse(articles []obModel.Articles) ArticleListResponse {
	var response ArticleListResponse

	for _, article := range articles {
		response.Articles = append(response.Articles, ToArticleGetResponse(&article))
	}

	response.Total = len(response.Articles)
	return response
}
