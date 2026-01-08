package user

import (
	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

type (
	UserRegisterRequest struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	UserRegisterResponse struct {
		ID int64 `json:"id"`
	}
)

func (r *UserRegisterRequest) ToModel() obModel.Users {
	return obModel.Users{
		Username: r.Username,
		Email:    r.Email,
		Password: r.Password,
	}
}
