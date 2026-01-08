package shared

import "golang.org/x/crypto/bcrypt"

func (u *usecase) ValidatePassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		u.resource.Logger.Errorf("[ValidatePassword] password validation failed: %s", err)
		return false
	}

	return true
}

type IValidatePassword interface {
	ValidatePassword(hashedPassword, password string) bool
}
