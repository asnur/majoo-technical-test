package users

import (
	"context"

	ucModel "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
)

func (u *usecase) Register(ctx context.Context, req ucModel.UserRegisterRequest) (ucModel.UserRegisterResponse, error) {
	var (
		response ucModel.UserRegisterResponse
		orm      = u.resource.Postgresql.DB
	)

	// Encrypt Password
	encryptedPassword, err := u.shared.EncryptPassword(req.Password)
	if err != nil {
		u.resource.Logger.Errorf("[Register] usecase user register encrypt password error: %s", err.Error())
		return response, err
	}

	req.Password = encryptedPassword

	// Create User
	createdUser, err := u.outbound.Repository.Users.Create(ctx, orm, req.ToModel())
	if err != nil {
		u.resource.Logger.Errorf("[Register] usecase user register create user error: %s", err.Error())
		return response, err
	}

	// Prepare Response
	response = ucModel.UserRegisterResponse{
		ID: createdUser.ID,
	}

	return response, nil
}

type IRegister interface {
	Register(ctx context.Context, req ucModel.UserRegisterRequest) (ucModel.UserRegisterResponse, error)
}
