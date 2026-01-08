package token

import (
	"context"
	"time"

	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/token"
	"github.com/golang-jwt/jwt/v5"
)

func (t *UseCaseSuite) TestAuthToken() {

	type (
		expected struct {
			hasAccessToken  bool
			hasRefreshToken bool
			tokenType       string
			hasExpiry       bool
			err             error
		}

		given struct {
			req      ucModel.AuthTokenRequest
			expected expected
		}

		testCases struct {
			name     string
			given    given
			expected expected
		}
	)

	testcases := []testCases{
		{
			name: "success generate auth token for user",
			given: given{
				req: ucModel.AuthTokenRequest{
					UserId: 1,
				},
			},
			expected: expected{
				hasAccessToken:  true,
				hasRefreshToken: true,
				tokenType:       "Bearer",
				hasExpiry:       true,
				err:             nil,
			},
		},
		{
			name: "success generate auth token for different user",
			given: given{
				req: ucModel.AuthTokenRequest{
					UserId: 999,
				},
			},
			expected: expected{
				hasAccessToken:  true,
				hasRefreshToken: true,
				tokenType:       "Bearer",
				hasExpiry:       true,
				err:             nil,
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func() {
			ctx := context.Background()
			// Setup mocks
			t.SetupTest()

			// Execute the function under test
			resp, err := t.usecase.AuthToken(ctx, tc.given.req)

			// Assertions
			t.Equal(tc.expected.err, err)

			if tc.expected.err == nil {
				// Check if access token exists and is valid
				if tc.expected.hasAccessToken {
					t.NotEmpty(resp.AccessToken)

					// Validate access token structure
					var accessToken ucModel.AccessToken
					token, err := jwt.ParseWithClaims(resp.AccessToken, &accessToken, func(token *jwt.Token) (interface{}, error) {
						return t.resource.Jwt.RsaPublicKey, nil
					})
					t.NoError(err)
					t.True(token.Valid)
					t.Equal(tc.given.req.UserId, accessToken.Data.UserId)
				}

				// Check if refresh token exists and is valid
				if tc.expected.hasRefreshToken {
					t.NotEmpty(resp.RefreshToken)

					// Validate refresh token structure
					var refreshToken ucModel.RefreshToken
					token, err := jwt.ParseWithClaims(resp.RefreshToken, &refreshToken, func(token *jwt.Token) (interface{}, error) {
						return t.resource.Jwt.RsaPublicKey, nil
					})
					t.NoError(err)
					t.True(token.Valid)
					t.NotEmpty(refreshToken.Data.AccessTokenId)
				}

				// Check token type
				if tc.expected.tokenType != "" {
					t.Equal(tc.expected.tokenType, resp.TokenType)
				}

				// Check expiry
				if tc.expected.hasExpiry {
					t.True(resp.Expiry.After(time.Now()))
					t.True(resp.Expiry.Before(time.Now().Add(2 * time.Hour))) // Should be within reasonable time
				}
			}
		})
	}
}
