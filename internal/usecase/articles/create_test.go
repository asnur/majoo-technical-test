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

func (t *UseCaseSuite) TestCreate() {

	type (
		UserGetRet struct {
			User obModel.Users
			err  error
		}

		ArticleCreateRet struct {
			Article *obModel.Articles
			err     error
		}

		expected struct {
			response ucModel.ArticleCreateResponse
			err      error
		}

		given struct {
			req              ucModel.ArticleCreateRequest
			userGetRet       UserGetRet
			articleCreateRet ArticleCreateRet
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
			name: "err get detail user",
			given: given{
				req: ucModel.ArticleCreateRequest{
					Title:    "Test Article",
					Content:  "This is a test article",
					AuthorID: 1,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{},
					err:  assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleCreateResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "err user not found",
			given: given{
				req: ucModel.ArticleCreateRequest{
					Title:    "Test Article",
					Content:  "This is a test article",
					AuthorID: 1,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{},
					err:  gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.ArticleCreateResponse{},
				err:      pkgErr.ErrUserNotFound,
			},
		},
		{
			name: "err create article",
			given: given{
				req: ucModel.ArticleCreateRequest{
					Title:    "Test Article",
					Content:  "This is a test article",
					AuthorID: 1,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
					},
					err: nil,
				},
				articleCreateRet: ArticleCreateRet{
					Article: &obModel.Articles{},
					err:     assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleCreateResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success create article",
			given: given{
				req: ucModel.ArticleCreateRequest{
					Title:    "Test Article",
					Content:  "This is a test article",
					AuthorID: 1,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
					},
					err: nil,
				},
				articleCreateRet: ArticleCreateRet{
					Article: &obModel.Articles{
						ID:       1,
						Title:    "Test Article",
						Content:  "This is a test article",
						AuthorID: 1,
						Author: obModel.Users{
							ID:       1,
							Username: "testuser",
							Email:    "testuser@example.com",
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleCreateResponse{
					ID:       1,
					Title:    "Test Article",
					Content:  "This is a test article",
					AuthorID: 1,
					Author:   "testuser",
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

			func() {
				t.mockUserRepo.EXPECT().
					Get(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(tc.given.userGetRet.User, tc.given.userGetRet.err)

				if tc.given.userGetRet.err != nil {
					return
				}

				t.mockArticleRepo.EXPECT().
					Create(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(tc.given.articleCreateRet.Article, tc.given.articleCreateRet.err)

				if tc.given.articleCreateRet.err != nil {
					return
				}
			}()

			// Execute the function under test
			resp, err := t.usecase.Create(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}

}
