package di

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/internal/outbound"
	"github.com/asnur/majoo-technical-test/internal/usecase"
	"github.com/asnur/majoo-technical-test/pkg/config"
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"go.uber.org/dig"
)

func Container() (*dig.Container, error) {
	container := dig.New()

	// Register Config
	if err := config.Register(container); err != nil {
		return nil, fmt.Errorf("[DI] failed to register config: %s", err)
	}

	// Register Resource
	if err := resource.Register(container); err != nil {
		return nil, fmt.Errorf("[DI] failed to register resource: %s", err)
	}

	// Register Outbound
	if err := outbound.Register(container); err != nil {
		return nil, fmt.Errorf("[DI] failed to register outbound: %s", err)
	}

	// Register Usecase
	if err := usecase.Register(container); err != nil {
		return nil, fmt.Errorf("[DI] failed to register usecase: %s", err)
	}

	return container, nil
}
