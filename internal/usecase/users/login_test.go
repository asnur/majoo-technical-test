package users

import (
	"context"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	ucModelToken "github.com/asnur/majoo-technical-test/internal/usecase/model/token"
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

func (t *UseCaseSuite) TestLogin() {

	type (
		UserGetRet struct {
			User obModel.Users
			err  error
		}

		ValidatePasswordRet struct {
			Valid bool
		}

		AuthTokenRet struct {
			Response ucModelToken.AuthTokenResponse
			err      error
		}

		expected struct {
			response ucModel.UserLoginResponse
			err      error
		}

		given struct {
			req                 ucModel.UserLoginRequest
			userGetRet          UserGetRet
			validatePasswordRet ValidatePasswordRet
			authTokenRet        AuthTokenRet
			expected            expected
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
				req: ucModel.UserLoginRequest{
					Email:    "testuser@example.com",
					Password: "password123",
				},
				userGetRet: UserGetRet{
					User: obModel.Users{},
					err:  gorm.ErrRecordNotFound,
				},
			},
			expected: expected{
				response: ucModel.UserLoginResponse{},
				err:      pkgErr.ErrInvalidCredentials,
			},
		},
		{
			name: "err get user",
			given: given{
				req: ucModel.UserLoginRequest{
					Email:    "testuser@example.com",
					Password: "password123",
				},
				userGetRet: UserGetRet{
					User: obModel.Users{},
					err:  assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.UserLoginResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "err invalid password",
			given: given{
				req: ucModel.UserLoginRequest{
					Email:    "testuser@example.com",
					Password: "wrongpassword",
				},
				userGetRet: UserGetRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
						Password: "encrypted_password123",
					},
					err: nil,
				},
				validatePasswordRet: ValidatePasswordRet{
					Valid: false,
				},
			},
			expected: expected{
				response: ucModel.UserLoginResponse{},
				err:      pkgErr.ErrInvalidCredentials,
			},
		},
		{
			name: "err generate auth token",
			given: given{
				req: ucModel.UserLoginRequest{
					Email:    "testuser@example.com",
					Password: "password123",
				},
				userGetRet: UserGetRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
						Password: "encrypted_password123",
					},
					err: nil,
				},
				validatePasswordRet: ValidatePasswordRet{
					Valid: true,
				},
				authTokenRet: AuthTokenRet{
					Response: ucModelToken.AuthTokenResponse{},
					err:      assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.UserLoginResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success login",
			given: given{
				req: ucModel.UserLoginRequest{
					Email:    "testuser@example.com",
					Password: "password123",
				},
				userGetRet: UserGetRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
						Password: "encrypted_password123",
					},
					err: nil,
				},
				validatePasswordRet: ValidatePasswordRet{
					Valid: true,
				},
				authTokenRet: AuthTokenRet{
					Response: ucModelToken.AuthTokenResponse{
						Token: oauth2.Token{
							AccessToken:  "access_token_123",
							RefreshToken: "refresh_token_123",
						},
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.UserLoginResponse{
					AccessToken:  "access_token_123",
					RefreshToken: "refresh_token_123",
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
			t.mockUserRepo.EXPECT().Get(ctx, gomock.Any(), tc.given.req.ToObModel()).Return(
				tc.given.userGetRet.User,
				tc.given.userGetRet.err,
			)

			// Only setup validate password mock if user get succeeds
			if tc.given.userGetRet.err == nil {
				t.mockShared.EXPECT().ValidatePassword(tc.given.userGetRet.User.Password, tc.given.req.Password).Return(
					tc.given.validatePasswordRet.Valid,
				)

				// Only setup auth token mock if password is valid
				if tc.given.validatePasswordRet.Valid {
					expectedTokenReq := ucModelToken.AuthTokenRequest{
						UserId: tc.given.userGetRet.User.ID,
					}

					t.mockToken.EXPECT().AuthToken(ctx, expectedTokenReq).Return(
						tc.given.authTokenRet.Response,
						tc.given.authTokenRet.err,
					)
				}
			}

			// Execute the function under test
			resp, err := t.usecase.Login(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}
}