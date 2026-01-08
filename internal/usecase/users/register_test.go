package users

import (
	"context"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func (t *UseCaseSuite) TestRegister() {

	type (
		EncryptPasswordRet struct {
			EncryptedPassword string
			err               error
		}

		UserCreateRet struct {
			User obModel.Users
			err  error
		}

		expected struct {
			response ucModel.UserRegisterResponse
			err      error
		}

		given struct {
			req                ucModel.UserRegisterRequest
			encryptPasswordRet EncryptPasswordRet
			userCreateRet      UserCreateRet
			expected           expected
		}

		testCases struct {
			name     string
			given    given
			expected expected
		}
	)

	testcases := []testCases{
		{
			name: "err encrypt password",
			given: given{
				req: ucModel.UserRegisterRequest{
					Username: "testuser",
					Email:    "testuser@example.com",
					Password: "password123",
				},
				encryptPasswordRet: EncryptPasswordRet{
					EncryptedPassword: "",
					err:               assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.UserRegisterResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "err create user",
			given: given{
				req: ucModel.UserRegisterRequest{
					Username: "testuser",
					Email:    "testuser@example.com",
					Password: "password123",
				},
				encryptPasswordRet: EncryptPasswordRet{
					EncryptedPassword: "encrypted_password123",
					err:               nil,
				},
				userCreateRet: UserCreateRet{
					User: obModel.Users{},
					err:  assert.AnError,
				},
			},
			expected: expected{
				response: ucModel.UserRegisterResponse{},
				err:      assert.AnError,
			},
		},
		{
			name: "success register user",
			given: given{
				req: ucModel.UserRegisterRequest{
					Username: "testuser",
					Email:    "testuser@example.com",
					Password: "password123",
				},
				encryptPasswordRet: EncryptPasswordRet{
					EncryptedPassword: "encrypted_password123",
					err:               nil,
				},
				userCreateRet: UserCreateRet{
					User: obModel.Users{
						ID:       1,
						Username: "testuser",
						Email:    "testuser@example.com",
						Password: "encrypted_password123",
					},
					err: nil,
				},
			},
			expected: expected{
				response: ucModel.UserRegisterResponse{
					ID: 1,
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

			// Setup mock expectations for encrypt password
			t.mockShared.EXPECT().EncryptPassword(tc.given.req.Password).Return(
				tc.given.encryptPasswordRet.EncryptedPassword,
				tc.given.encryptPasswordRet.err,
			)

			// Only setup user create mock if encrypt password succeeds
			if tc.given.encryptPasswordRet.err == nil {
				// Expected user data to be created - copy from request and modify password
				expectedUser := tc.given.req.ToModel()
				expectedUser.Password = tc.given.encryptPasswordRet.EncryptedPassword

				t.mockUserRepo.EXPECT().Create(ctx, gomock.Any(), expectedUser).Return(
					tc.given.userCreateRet.User,
					tc.given.userCreateRet.err,
				)
			}

			// Execute the function under test
			resp, err := t.usecase.Register(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)
			t.Equal(tc.expected.response, resp)
		})
	}
}
