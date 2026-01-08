package outbound

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/internal/outbound/cache"
	"github.com/asnur/majoo-technical-test/internal/outbound/repository"
	"go.uber.org/dig"
)

type (
	Outbound struct {
		dig.In

		Cache cache.Cache

		Repository repository.Repository
	}
)

func Register(container *dig.Container) error {
	if err := cache.Register(container); err != nil {
		return fmt.Errorf("[DI] failed to register Cache: %s", err)
	}

	if err := repository.Register(container); err != nil {
		return fmt.Errorf("[DI] failed to register Repository: %s", err)
	}

	return nil
}
