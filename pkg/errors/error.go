package errors

import (
	"errors"
	"net/http"
)

var (
	ErrInternalServerError = errors.New("Internal Server Error")
	ErrInvalidCredentials  = errors.New("Invalid Credentials")
	ErrUserNotFound        = errors.New("User Not Found")
	ErrArticleNotFound     = errors.New("Article Not Found")
)

func NewErrorResponse(err error) (int, error) {
	switch err {
	case ErrInvalidCredentials:
		return http.StatusUnauthorized, err
	case ErrUserNotFound,
		ErrArticleNotFound:
		return http.StatusNotFound, err
	default:
		return http.StatusInternalServerError, ErrInternalServerError
	}
}
