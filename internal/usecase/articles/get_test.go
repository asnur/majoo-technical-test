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

func (t *UseCaseSuite) TestGet() {

	type (
		ArticleGetRet struct {
			Article *obModel.Articles
			err     error
		}

		expected struct {
			response ucModel.ArticleGetResponse
			err      error
		}

		given struct {
			req           ucModel.ArticleGetRequest
			articleGetRet ArticleGetRet
			expected      expected
		}

		testCases struct {
			name     string
			given    given
			expected expected
		}
	)

	testcases := []testCases{
		{
			name: "err article not found",
			given: given{
				req: ucModel.ArticleGetRequest{
					ID: 1,
				},
				articleGetRet: ArticleGetRet{
					Article: nil,
					err:     gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.ArticleGetResponse{},
				err:      pkgErr.ErrArticleNotFound,
			},
		},
		{
			name: "err get article",
			given: given{
				req: ucModel.ArticleGetRequest{
					ID: 1,
				},
				articleGetRet: ArticleGetRet{
					Article: nil,
					err:     assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleGetResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success get article",
			given: given{
				req: ucModel.ArticleGetRequest{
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
							Email:    "testuser@example.com",
						},
						Tags: []obModel.Tags{
							{ID: 1, Name: "golang"},
							{ID: 2, Name: "testing"},
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleGetResponse{
					ID:       1,
					Title:    "Test Article",
					Content:  "This is a test article",
					AuthorID: 1,
					Author:   "testuser",
					Tags:     []string{"golang", "testing"},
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

			// Setup mock expectations
			t.mockArticleRepo.EXPECT().Get(ctx, gomock.Any(), tc.given.req.ToObModel()).Return(
				tc.given.articleGetRet.Article,
				tc.given.articleGetRet.err,
			)

			// Execute the function under test
			resp, err := t.usecase.Get(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}
}

func (t *UseCaseSuite) TestGetAll() {

	type (
		ArticleGetAllRet struct {
			Articles []obModel.Articles
			err      error
		}

		expected struct {
			response ucModel.ArticleListResponse
			err      error
		}

		given struct {
			req              ucModel.ArticleGetListRequest
			articleGetAllRet ArticleGetAllRet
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
			name: "err get all articles",
			given: given{
				req: ucModel.ArticleGetListRequest{
					Limit:  10,
					Offset: 0,
				},
				articleGetAllRet: ArticleGetAllRet{
					Articles: nil,
					err:      assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleListResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success get all articles with default limit",
			given: given{
				req: ucModel.ArticleGetListRequest{
					Limit:  0, // Should use default limit 10
					Offset: 0,
				},
				articleGetAllRet: ArticleGetAllRet{
					Articles: []obModel.Articles{
						{
							ID:       1,
							Title:    "Test Article 1",
							Content:  "This is test article 1",
							AuthorID: 1,
							Author: obModel.Users{
								ID:       1,
								Username: "testuser1",
							},
						},
						{
							ID:       2,
							Title:    "Test Article 2",
							Content:  "This is test article 2",
							AuthorID: 2,
							Author: obModel.Users{
								ID:       2,
								Username: "testuser2",
							},
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleListResponse{
					Articles: []ucModel.ArticleGetResponse{
						{
							ID:       1,
							Title:    "Test Article 1",
							Content:  "This is test article 1",
							AuthorID: 1,
							Author:   "testuser1",
							Tags:     nil,
						},
						{
							ID:       2,
							Title:    "Test Article 2",
							Content:  "This is test article 2",
							AuthorID: 2,
							Author:   "testuser2",
							Tags:     nil,
						},
					},
					Total: 2,
				},
				err: nil,
			},
		},
		{
			name: "success get all articles with custom limit",
			given: given{
				req: ucModel.ArticleGetListRequest{
					Limit:  5,
					Offset: 0,
				},
				articleGetAllRet: ArticleGetAllRet{
					Articles: []obModel.Articles{
						{
							ID:       1,
							Title:    "Test Article 1",
							Content:  "This is test article 1",
							AuthorID: 1,
							Author: obModel.Users{
								ID:       1,
								Username: "testuser1",
							},
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleListResponse{
					Articles: []ucModel.ArticleGetResponse{
						{
							ID:       1,
							Title:    "Test Article 1",
							Content:  "This is test article 1",
							AuthorID: 1,
							Author:   "testuser1",
							Tags:     nil,
						},
					},
					Total: 1,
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

			// Determine limit to expect (default to 10 if 0)
			expectedLimit := tc.given.req.Limit
			if expectedLimit == 0 {
				expectedLimit = 10
			}

			// Setup mock expectations
			t.mockArticleRepo.EXPECT().GetAll(ctx, gomock.Any(), expectedLimit, tc.given.req.Offset).Return(
				tc.given.articleGetAllRet.Articles,
				tc.given.articleGetAllRet.err,
			)

			// Execute the function under test
			resp, err := t.usecase.GetAll(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}
}

func (t *UseCaseSuite) TestGetByAuthor() {

	type (
		UserGetRet struct {
			User obModel.Users
			err  error
		}

		ArticleGetByAuthorRet struct {
			Articles []obModel.Articles
			err      error
		}

		expected struct {
			response ucModel.ArticleListResponse
			err      error
		}

		given struct {
			req                   ucModel.ArticleGetListRequest
			userGetRet            UserGetRet
			articleGetByAuthorRet ArticleGetByAuthorRet
			expected              expected
		}

		testCases struct {
			name     string
			given    given
			expected expected
		}
	)

	testcases := []testCases{
		{
			name: "err user not found",
			given: given{
				req: ucModel.ArticleGetListRequest{
					AuthorID: 1,
					Limit:    10,
					Offset:   0,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{},
					err:  gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.ArticleListResponse{},
				err:      pkgErr.ErrUserNotFound,
			},
		},
		{
			name: "err get user",
			given: given{
				req: ucModel.ArticleGetListRequest{
					AuthorID: 1,
					Limit:    10,
					Offset:   0,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{},
					err:  assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleListResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "err get articles by author",
			given: given{
				req: ucModel.ArticleGetListRequest{
					AuthorID: 1,
					Limit:    10,
					Offset:   0,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
					},
					err: nil,
				},
				articleGetByAuthorRet: ArticleGetByAuthorRet{
					Articles: nil,
					err:      assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.ArticleListResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success get articles by author",
			given: given{
				req: ucModel.ArticleGetListRequest{
					AuthorID: 1,
					Limit:    0, // Should use default limit 10
					Offset:   0,
				},
				userGetRet: UserGetRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
					},
					err: nil,
				},
				articleGetByAuthorRet: ArticleGetByAuthorRet{
					Articles: []obModel.Articles{
						{
							ID:       1,
							Title:    "Test Article",
							Content:  "This is a test article",
							AuthorID: 1,
							Author: obModel.Users{
								ID:       1,
								Username: "testuser",
							},
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.ArticleListResponse{
					Articles: []ucModel.ArticleGetResponse{
						{
							ID:       1,
							Title:    "Test Article",
							Content:  "This is a test article",
							AuthorID: 1,
							Author:   "testuser",
							Tags:     nil,
						},
					},
					Total: 1,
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

			// Setup mock expectations for user get
			t.mockUserRepo.EXPECT().Get(ctx, gomock.Any(), obModel.Users{ID: tc.given.req.AuthorID}).Return(
				tc.given.userGetRet.User,
				tc.given.userGetRet.err,
			)

			// Only setup article get mock if user get succeeds
			if tc.given.userGetRet.err == nil {
				expectedLimit := tc.given.req.Limit
				if expectedLimit == 0 {
					expectedLimit = 10
				}

				t.mockArticleRepo.EXPECT().GetByAuthor(ctx, gomock.Any(), tc.given.req.AuthorID, expectedLimit, tc.given.req.Offset).Return(
					tc.given.articleGetByAuthorRet.Articles,
					tc.given.articleGetByAuthorRet.err,
				)
			}

			// Execute the function under test
			resp, err := t.usecase.GetByAuthor(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}
}
