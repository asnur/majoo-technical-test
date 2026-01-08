package auth

import (
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/token"
)

type (
	RefreshTokenRequest struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
	}
)

func (r *RefreshTokenRequest) ToUcModel() ucModel.RefreshTokenRequest {
	return ucModel.RefreshTokenRequest{
		RefreshToken: r.RefreshToken,
	}
}
