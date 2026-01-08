package user

import (
	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

type (
	UserLoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	UserLoginResponse struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
)

func (u *UserLoginRequest) ToObModel() obModel.Users {
	return obModel.Users{
		Email: u.Email,
	}
}
