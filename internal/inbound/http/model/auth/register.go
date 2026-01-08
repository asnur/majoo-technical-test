package auth

import (
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
)

type (
	RegisterRequest struct {
		Username string `json:"username" validate:"required"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6"`
	}
)

func (r *RegisterRequest) ToUcModel() ucModel.UserRegisterRequest {
	return ucModel.UserRegisterRequest{
		Username: r.Username,
		Email:    r.Email,
		Password: r.Password,
	}
}
