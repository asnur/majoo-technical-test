package token

import (
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"go.uber.org/dig"
)

type (
	Usecase interface {
		IAuthToken
		IRefreshToken
	}

	usecase struct {
		dig.In

		resource resource.Resource
	}
)

func New(resource resource.Resource) Usecase {
	return &usecase{
		resource: resource,
	}
}
