package auth

import (
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
)

type (
	LoginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6"`
	}
)

func (r *LoginRequest) ToUcModel() ucModel.UserLoginRequest {
	return ucModel.UserLoginRequest{
		Email:    r.Email,
		Password: r.Password,
	}
}
