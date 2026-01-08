package repository

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/internal/outbound/repository/articles"
	"github.com/asnur/majoo-technical-test/internal/outbound/repository/users"
	"go.uber.org/dig"
)

type (
	Repository struct {
		dig.In

		Articles articles.Repository
		Users    users.Repository
	}
)

func Register(container *dig.Container) error {
	if err := container.Provide(articles.New); err != nil {
		return fmt.Errorf("[DI] failed to register articles repository: %s", err)
	}

	if err := container.Provide(users.New); err != nil {
		return fmt.Errorf("[DI] failed to register users repository: %s", err)
	}

	return nil
}
