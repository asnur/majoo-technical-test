package resource

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/pkg/resource/injection"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	// Register PostgreSQL
	if err := container.Provide(injection.NewPostgresql); err != nil {
		return fmt.Errorf("[DI] failed to register Postgresql: %s", err)
	}

	// Register Redis
	if err := container.Provide(injection.NewRedis); err != nil {
		return fmt.Errorf("[DI] failed to register Redis: %s", err)
	}

	// Register Server
	if err := container.Provide(injection.NewServer); err != nil {
		return fmt.Errorf("[DI] failed to register Server: %s", err)
	}

	// Register Logger
	if err := container.Provide(injection.NewLogger); err != nil {
		return fmt.Errorf("[DI] failed to register Logger: %s", err)
	}

	// Register JWT
	if err := container.Provide(injection.NewJwt); err != nil {
		return fmt.Errorf("[DI] failed to register Jwt: %s", err)
	}

	return nil
}
