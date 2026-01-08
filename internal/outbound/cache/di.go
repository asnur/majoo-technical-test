package cache

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/internal/outbound/cache/articles"
	"github.com/asnur/majoo-technical-test/internal/outbound/cache/users"
	"go.uber.org/dig"
)

type (
	Cache struct {
		dig.In

		Users    users.Cache
		Articles articles.Cache
	}
)

func Register(container *dig.Container) error {
	if err := container.Provide(users.New); err != nil {
		return fmt.Errorf("[DI] failed to register users cache: %s", err)
	}

	if err := container.Provide(articles.New); err != nil {
		return fmt.Errorf("[DI] failed to register articles cache: %s", err)
	}

	return nil
}
