package shared

import "golang.org/x/crypto/bcrypt"

func (u *usecase) EncryptPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		u.resource.Logger.Errorf("[EncryptPassword] failed to encrypt password: %s", err)
		return "", err
	}

	return string(hashedPassword), nil
}

type IEncryptPassword interface {
	EncryptPassword(password string) (string, error)
}
