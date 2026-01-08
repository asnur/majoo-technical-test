package shared

import (
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"go.uber.org/dig"
)

type (
	Usecase interface {
		IEncryptPassword
		IValidatePassword
		IValidateToken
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
