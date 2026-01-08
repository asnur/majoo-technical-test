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

func (t *UseCaseSuite) TestDelete() {

	type (
		ArticleGetRet struct {
			Article *obModel.Articles
			err     error
		}

		ArticleDeleteRet struct {
			err error
		}

		expected struct {
			response ucModel.ArticleDeleteResponse
			err      error
		}

		given struct {
			req              ucModel.ArticleDeleteRequest
			articleGetRet    ArticleGetRet
			articleDeleteRet ArticleDeleteRet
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
				req: ucModel.ArticleDeleteRequest{
					ID: 1,
				},
				articleGetRet: ArticleGetRet{
					Article: nil,
					err:     gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.ArticleDeleteResponse{},
				err:      pkgErr.ErrArticleNotFound,
			},
		},
		{
			name: "err get article",
			given: given{
				req: ucModel.ArticleDeleteRequest{
					ID: 1,
				},
				articleGetRet: ArticleGetRet{
					Article: nil,
					err:     assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleDeleteResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "err article not found on delete",
			given: given{
				req: ucModel.ArticleDeleteRequest{
					ID: 1,
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Test Article",
						Content:  "This is a test article",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleDeleteRet: ArticleDeleteRet{
					err: gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.ArticleDeleteResponse{},
				err:      pkgErr.ErrArticleNotFound,
			},
		},
		{
			name: "err delete article",
			given: given{
				req: ucModel.ArticleDeleteRequest{
					ID: 1,
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Test Article",
						Content:  "This is a test article",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleDeleteRet: ArticleDeleteRet{
					err: assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleDeleteResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success delete article",
			given: given{
				req: ucModel.ArticleDeleteRequest{
					ID: 1,
				},
				articleGetRet: ArticleGetRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Test Article",
						Content:  "This is a test article",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
						},
					},
					err: nil,
				},
				articleDeleteRet: ArticleDeleteRet{
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleDeleteResponse{
					Message: "Article deleted successfully",
					ID:      1,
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
			t.mockArticleRepo.EXPECT().Get(ctx, gomock.Any(), tc.given.req.ToObModel()).Return(
				tc.given.articleGetRet.Article,
				tc.given.articleGetRet.err,
			)

			// Only setup delete mock if get succeeds
			if tc.given.articleGetRet.err == nil {
				t.mockArticleRepo.EXPECT().Delete(ctx, gomock.Any(), tc.given.req.ID).Return(
					tc.given.articleDeleteRet.err,
				)
			}

			// Execute the function under test
			resp, err := t.usecase.Delete(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}
}