package resource

import (
	"github.com/asnur/majoo-technical-test/pkg/config"
	"github.com/asnur/majoo-technical-test/pkg/resource/injection"
	"go.uber.org/dig"
)

type Resource struct {
	dig.In

	// Resources
	Postgresql injection.Postgresql
	Redis      injection.Redis
	Server     injection.Server
	Logger     injection.Logger
	Jwt        injection.Jwt

	// Configs
	PostgreConfig config.PostgreConfig
	RedisConfig   config.RedisConfig
	ServerConfig  config.ServerConfig
	TokenConfig   config.TokenConfig
}
