package token

import (
	"context"
	"fmt"
	"strconv"

	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/token"
	"github.com/golang-jwt/jwt/v5"
)

func (u *usecase) RefreshToken(ctx context.Context, req ucModel.RefreshTokenRequest) (ucModel.RefreshTokenResponse, error) {
	var (
		response ucModel.RefreshTokenResponse
	)

	refreshToken, err := u.parseRefreshToken(req.RefreshToken)
	if err != nil {
		u.resource.Logger.WithContext(ctx).Error(fmt.Sprintf("[usecase.token.RefreshToken] - Error parsing refresh token: %v", err))
		return response, err
	}

	userId, err := strconv.ParseInt(refreshToken.Subject, 10, 64)
	if err != nil {
		u.resource.Logger.WithContext(ctx).Error(fmt.Sprintf("[usecase.token.RefreshToken] - Error parsing user id: %v", err))
		return response, err
	}

	authToken, err := u.AuthToken(ctx, ucModel.AuthTokenRequest{
		UserId: userId,
	})
	if err != nil {
		u.resource.Logger.WithContext(ctx).Error(fmt.Sprintf("[usecase.token.RefreshToken] - Error generate auth token: %v", err))
		return response, err
	}

	response = ucModel.RefreshTokenResponse(authToken)
	return response, nil

}

func (u *usecase) parseRefreshToken(refreshToken string) (*ucModel.RefreshToken, error) {
	var validated ucModel.RefreshToken
	_, err := jwt.ParseWithClaims(refreshToken, &validated, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("invalid signing method: %v", token.Header["alg"])
		}

		return u.resource.Jwt.RsaPublicKey, nil
	})

	if err != nil {
		return nil, err
	}

	return &validated, err
}

type IRefreshToken interface {
	RefreshToken(ctx context.Context, req ucModel.RefreshTokenRequest) (ucModel.RefreshTokenResponse, error)
}
