package users

import (
	"github.com/asnur/majoo-technical-test/internal/outbound"
	"github.com/asnur/majoo-technical-test/internal/usecase/shared"
	"github.com/asnur/majoo-technical-test/internal/usecase/token"
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"go.uber.org/dig"
)

type (
	Usecase interface {
		IRegister
		ILogin
	}

	usecase struct {
		dig.In

		outbound outbound.Outbound
		resource resource.Resource
		shared   shared.Usecase
		token    token.Usecase
	}
)

func New(outbound outbound.Outbound, resource resource.Resource, shared shared.Usecase, token token.Usecase) Usecase {
	return &usecase{
		outbound: outbound,
		resource: resource,
		shared:   shared,
		token:    token,
	}
}
