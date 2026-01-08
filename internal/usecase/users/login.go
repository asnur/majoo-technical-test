package users

import (
	"context"
	"errors"
	"fmt"

	ucModelToken "github.com/asnur/majoo-technical-test/internal/usecase/model/token"
	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"gorm.io/gorm"
)

func (u *usecase) Login(ctx context.Context, req ucModel.UserLoginRequest) (ucModel.UserLoginResponse, error) {
	var (
		response ucModel.UserLoginResponse
		orm      = u.resource.Postgresql.DB
	)

	user, err := u.outbound.Repository.Users.Get(ctx, orm, req.ToObModel())
	if err != nil {
		u.resource.Logger.WithContext(ctx).Error(fmt.Sprintf("[usecase.users.Login] - Error get user by email: %v", err))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response, pkgErr.ErrInvalidCredentials
		}

		return response, err
	}

	valid := u.shared.ValidatePassword(user.Password, req.Password)
	if !valid {
		u.resource.Logger.WithContext(ctx).Warn(fmt.Sprintf("[usecase.users.Login] - Invalid password for email: %s", req.Email))
		return response, pkgErr.ErrInvalidCredentials
	}

	authToken, err := u.token.AuthToken(ctx, ucModelToken.AuthTokenRequest{
		UserId: user.ID,
	})
	if err != nil {
		u.resource.Logger.WithContext(ctx).Error(fmt.Sprintf("[usecase.users.Login] - Error generate auth token: %v", err))
		return response, err
	}

	response = ucModel.UserLoginResponse{
		AccessToken:  authToken.Token.AccessToken,
		RefreshToken: authToken.Token.RefreshToken,
	}

	return response, nil
}

type ILogin interface {
	Login(ctx context.Context, req ucModel.UserLoginRequest) (ucModel.UserLoginResponse, error)
}
