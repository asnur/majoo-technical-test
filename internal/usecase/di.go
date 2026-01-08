package usecase

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/internal/usecase/articles"
	"github.com/asnur/majoo-technical-test/internal/usecase/shared"
	"github.com/asnur/majoo-technical-test/internal/usecase/token"
	"github.com/asnur/majoo-technical-test/internal/usecase/users"
	"go.uber.org/dig"
)

type (
	Usecase struct {
		dig.In

		Articles articles.Usecase
		User     users.Usecase
		Shared   shared.Usecase
		Token    token.Usecase
	}
)

func Register(container *dig.Container) error {
	if err := container.Provide(articles.New); err != nil {
		return fmt.Errorf("[DI] failed to register articles usecase: %s", err)
	}

	if err := container.Provide(users.New); err != nil {
		return fmt.Errorf("[DI] failed to register users usecase: %s", err)
	}

	if err := container.Provide(shared.New); err != nil {
		return fmt.Errorf("[DI] failed to register shared usecase: %s", err)
	}

	if err := container.Provide(token.New); err != nil {
		return fmt.Errorf("[DI] failed to register token usecase: %s", err)
	}

	return nil
}
