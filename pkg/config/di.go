package config

import (
	"fmt"

	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	// Register Server Config
	if err := container.Provide(NewServerConfig); err != nil {
		return fmt.Errorf("[DI] failed to register ServerConfig: %s", err)
	}

	// PostgreSQL Config
	if err := container.Provide(NewPostgreConfig); err != nil {
		return fmt.Errorf("[DI] failed to register PostgreConfig: %s", err)
	}

	// Redis Config
	if err := container.Provide(NewRedisConfig); err != nil {
		return fmt.Errorf("[DI] failed to register RedisConfig: %s", err)
	}

	// Token Config
	if err := container.Provide(NewTokenConfig); err != nil {
		return fmt.Errorf("[DI] failed to register TokenConfig: %s", err)
	}

	return nil
}
