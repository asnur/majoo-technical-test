package token

import (
	"context"
	"time"

	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/token"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func (t *UseCaseSuite) TestRefreshToken() {

	type (
		AuthTokenSetup struct {
			userId int64
		}

		expected struct {
			hasAccessToken  bool
			hasRefreshToken bool
			tokenType       string
			hasExpiry       bool
			err             error
		}

		given struct {
			req            ucModel.RefreshTokenRequest
			authTokenSetup *AuthTokenSetup // If not nil, will generate valid auth token first
			expected       expected
		}

		testCases struct {
			name     string
			given    given
			expected expected
		}
	)

	testcases := []testCases{
		{
			name: "err invalid refresh token format",
			given: given{
				req: ucModel.RefreshTokenRequest{
					RefreshToken: "invalid-token-format",
				},
			},
			expected: expected{
				hasAccessToken:  false,
				hasRefreshToken: false,
				err:             assert.AnError,
			},
		},
		{
			name: "err empty refresh token",
			given: given{
				req: ucModel.RefreshTokenRequest{
					RefreshToken: "",
				},
			},
			expected: expected{
				hasAccessToken:  false,
				hasRefreshToken: false,
				err:             assert.AnError,
			},
		},
		{
			name: "err invalid signing method",
			given: given{
				req: ucModel.RefreshTokenRequest{
					RefreshToken: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c", // HMAC signed token
				},
			},
			expected: expected{
				hasAccessToken:  false,
				hasRefreshToken: false,
				err:             assert.AnError,
			},
		},
		{
			name:  "err invalid user id in subject",
			given: given{
				// Will create a refresh token with invalid subject (non-numeric)
			},
			expected: expected{
				hasAccessToken:  false,
				hasRefreshToken: false,
				err:             assert.AnError,
			},
		},
		{
			name: "success refresh token for user 1",
			given: given{
				authTokenSetup: &AuthTokenSetup{
					userId: 1,
				},
				// req.RefreshToken will be set from authTokenSetup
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
			name: "success refresh token for user 999",
			given: given{
				authTokenSetup: &AuthTokenSetup{
					userId: 999,
				},
				// req.RefreshToken will be set from authTokenSetup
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

			// Setup auth token if needed
			if tc.given.authTokenSetup != nil {
				authResp, err := t.usecase.AuthToken(ctx, ucModel.AuthTokenRequest{
					UserId: tc.given.authTokenSetup.userId,
				})
				t.Require().NoError(err)
				tc.given.req.RefreshToken = authResp.RefreshToken
			}

			// Setup invalid user id refresh token if needed
			if tc.name == "err invalid user id in subject" {
				// Create a refresh token with invalid subject
				timeNow := time.Now()
				invalidRefreshToken := ucModel.RefreshToken{
					RegisteredClaims: jwt.RegisteredClaims{
						ID:        uuid.New().String(),
						ExpiresAt: jwt.NewNumericDate(timeNow.Add(24 * time.Hour)),
						IssuedAt:  jwt.NewNumericDate(timeNow.Add(-time.Minute)),
						Issuer:    "majoo-test",
						Audience:  jwt.ClaimStrings([]string{"majoo-test"}),
						Subject:   "invalid-user-id", // Non-numeric subject
					},
					Data: ucModel.RefreshTokenClaimData{
						AccessTokenId: uuid.New().String(),
					},
				}

				jwtToken := jwt.NewWithClaims(jwt.SigningMethodRS256, invalidRefreshToken)
				invalidRefreshTokenStr, err := jwtToken.SignedString(t.resource.Jwt.RsaPrivateKey)
				t.Require().NoError(err)
				tc.given.req.RefreshToken = invalidRefreshTokenStr
			}

			// Execute the function under test
			resp, err := t.usecase.RefreshToken(ctx, tc.given.req)

			// Assertions
			if tc.expected.err != nil {
				t.Error(err)
			} else {
				t.NoError(err)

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

					if tc.given.authTokenSetup != nil {
						t.Equal(tc.given.authTokenSetup.userId, accessToken.Data.UserId)
					}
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
