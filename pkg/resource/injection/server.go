package injection

import (
	"github.com/asnur/majoo-technical-test/pkg/config"
	"github.com/gofiber/fiber/v2"
)

type (
	Server struct {
		Http *fiber.App
	}
)

func NewServer(config config.ServerConfig) (Server, error) {
	app := fiber.New(fiber.Config{})

	return Server{Http: app}, nil
}
