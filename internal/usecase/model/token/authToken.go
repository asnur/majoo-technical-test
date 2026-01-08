package token

import (
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
)

type (
	AuthTokenRequest struct {
		UserId int64 `json:"user_id"`
	}

	AuthTokenResponse struct {
		oauth2.Token
	}

	AccessToken struct {
		jwt.RegisteredClaims
		Data AccessTokenClaimData `json:"dat"`
	}

	AccessTokenClaimData struct {
		UserId int64 `json:"user_id"`
		//additional future information here
	}
)
