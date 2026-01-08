package config

import "time"

type (
	PostgreConfig struct {
		PostgresHost                  string        `envconfig:"POSTGRES_HOST" required:"true"`
		PostgresPort                  int           `envconfig:"POSTGRES_PORT" default:"5432"`
		PostgresUsername              string        `envconfig:"POSTGRES_USERNAME" required:"true"`
		PostgresPassword              string        `envconfig:"POSTGRES_PASSWORD" required:"true"`
		PostgresDatabase              string        `envconfig:"POSTGRES_DATABASE" required:"true"`
		PostgresSSLMode               string        `envconfig:"POSTGRES_SSL_MODE" default:"disable"`
		PostgresMaxIdleConnection     int           `envconfig:"POSTGRES_MAX_IDLE_CONNECTION" default:"10"`
		PostgresMaxOpenConnection     int           `envconfig:"POSTGRES_MAX_OPEN_CONNECTION" default:"200"`
		PostgresMaxLifetimeConnection time.Duration `envconfig:"POSTGRES_MAX_LIFETIME_CONNECTION" default:"1h"`
	}
)

func NewPostgreConfig() (PostgreConfig, error) {
	config := PostgreConfig{}
	if err := NewConfig(&config); err != nil {
		return PostgreConfig{}, err
	}

	return config, nil
}
