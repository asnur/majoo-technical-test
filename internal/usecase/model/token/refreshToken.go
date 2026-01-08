package token

import (
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
)

type (
	RefreshTokenRequest struct {
		RefreshToken string `json:"refresh_token"`
	}

	RefreshTokenResponse struct {
		oauth2.Token
	}

	RefreshToken struct {
		jwt.RegisteredClaims
		Data RefreshTokenClaimData `json:"dat"`
	}

	RefreshTokenClaimData struct {
		AccessTokenId string `json:"token_id,omitempty"`
		//additional future information here
	}
)
