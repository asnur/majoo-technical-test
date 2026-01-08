package articles

import (
	"context"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

func (t *UseCaseSuite) TestUpdate() {

	type (
		ArticleGetRet struct {
			Article *obModel.Articles
			err     error
		}

		ArticleUpdateRet struct {
			Article *obModel.Articles
			err     error
		}

		expected struct {
			response ucModel.ArticleUpdateResponse
			err      error
		}

		given struct {
			req              ucModel.ArticleUpdateRequest
			articleGetRet    ArticleGetRet
			articleUpdateRet ArticleUpdateRet
			expected         expected
		}

		testCases struct {
			name     string
			given    given
			expected expected
		}
	)

	testcases := []testCases{
		{
			name: "err article not found on get",
			given: given{
				req: ucModel.ArticleUpdateRequest{
					ID:      1,
					Title:   "Updated Title",
					Content: "Updated content",
					Tags:    []string{"updated", "test"},
				},
				articleGetRet: ArticleGetRet{
					Article: nil,
					err:     gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.ArticleUpdateResponse{},
				err:      pkgErr.ErrArticleNotFound,
			},
		},
		{
			name: "err get article",
			given: given{
				req: ucModel.ArticleUpdateRequest{
					ID:      1,
					Title:   "Updated Title",
					Content: "Updated content",
				},
				articleGetRet: ArticleGetRet{
					Article: nil,
					err:     assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleUpdateResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "err article not found on update",
			given: given{
				req: ucModel.ArticleUpdateRequest{
					ID:      1,
					Title:   "Updated Title",
					Content: "Updated content",
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Original Title",
						Content:  "Original content",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleUpdateRet: ArticleUpdateRet{
					Article: nil,
					err:     gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.ArticleUpdateResponse{},
				err:      pkgErr.ErrArticleNotFound,
			},
		},
		{
			name: "err update article",
			given: given{
				req: ucModel.ArticleUpdateRequest{
					ID:      1,
					Title:   "Updated Title",
					Content: "Updated content",
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Original Title",
						Content:  "Original content",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleUpdateRet: ArticleUpdateRet{
					Article: nil,
					err:     assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleUpdateResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success update article with title and content",
			given: given{
				req: ucModel.ArticleUpdateRequest{
					ID:      1,
					Title:   "Updated Title",
					Content: "Updated content",
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Original Title",
						Content:  "Original content",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleUpdateRet: ArticleUpdateRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Updated Title",
						Content:  "Updated content",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleUpdateResponse{
					ID:       1,
					Title:    "Updated Title",
					Content:  "Updated content",
					AuthorID: 1,
					Author:   "testuser",
					Tags:     nil,
				},
				err: nil,
			},
		},
		{
			name: "success update article with tags",
			given: given{
				req: ucModel.ArticleUpdateRequest{
					ID:      1,
					Title:   "Updated Title",
					Content: "Updated content",
					Tags:    []string{"golang", "testing", "updated"},
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Original Title",
						Content:  "Original content",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleUpdateRet: ArticleUpdateRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Updated Title",
						Content:  "Updated content",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
						Tags: []obModel.Tags{
							{ID: 1, Name: "golang"},
							{ID: 2, Name: "testing"},
							{ID: 3, Name: "updated"},
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleUpdateResponse{
					ID:       1,
					Title:    "Updated Title",
					Content:  "Updated content",
					AuthorID: 1,
					Author:   "testuser",
					Tags:     []string{"golang", "testing", "updated"},
				},
				err: nil,
			},
		},
		{
			name: "success update article with partial data (only title)",
			given: given{
				req: ucModel.ArticleUpdateRequest{
					ID:    1,
					Title: "Only Title Updated",
					// Content and Tags are empty, should not update them
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Original Title",
						Content:  "Original content",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleUpdateRet: ArticleUpdateRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Only Title Updated",
						Content:  "Original content", // Should remain original
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleUpdateResponse{
					ID:       1,
					Title:    "Only Title Updated",
					Content:  "Original content",
					AuthorID: 1,
					Author:   "testuser",
					Tags:     nil,
				},
				err: nil,
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func() {
			ctx := context.Background()
			// Setup mocks
			t.SetupTest()

			// Setup mock expectations for getting article
			t.mockArticleRepo.EXPECT().Get(ctx, gomock.Any(), obModel.Articles{ID: tc.given.req.ID}).Return(
				tc.given.articleGetRet.Article,
				tc.given.articleGetRet.err,
			)

			// Only setup update mock if get succeeds
			if tc.given.articleGetRet.err == nil {
				// Expected article data to be updated - copy from get result and modify based on request
				expectedArticle := *tc.given.articleGetRet.Article
				if tc.given.req.Title != "" {
					expectedArticle.Title = tc.given.req.Title
				}
				if tc.given.req.Content != "" {
					expectedArticle.Content = tc.given.req.Content
				}
				if len(tc.given.req.Tags) > 0 {
					var tags []obModel.Tags
					for _, tagName := range tc.given.req.Tags {
						tags = append(tags, obModel.Tags{
							Name: tagName,
						})
					}
					expectedArticle.Tags = tags
				}

				t.mockArticleRepo.EXPECT().Update(ctx, gomock.Any(), tc.given.req.ID, expectedArticle).Return(
					tc.given.articleUpdateRet.Article,
					tc.given.articleUpdateRet.err,
				)
			}

			// Execute the function under test
			resp, err := t.usecase.Update(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}
}