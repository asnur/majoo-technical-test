package articles

import (
	"github.com/asnur/majoo-technical-test/internal/outbound"
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"go.uber.org/dig"
)

type (
	Usecase interface {
		ICreate
		IGet
		IUpdate
		IDelete
	}

	usecase struct {
		dig.In

		outbound outbound.Outbound
		resource resource.Resource
	}
)

func New(outbound outbound.Outbound, resource resource.Resource) Usecase {
	return &usecase{
		outbound: outbound,
		resource: resource,
	}
}
