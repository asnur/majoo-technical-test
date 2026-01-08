package main

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/internal/inbound/http"
	"github.com/asnur/majoo-technical-test/pkg/di"
	"github.com/asnur/majoo-technical-test/pkg/resource"
)

// @title Majoo Blog API
// @version 1.0
// @description This is a blog API server for Majoo technical test.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
// @schemes http https

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	// Init Container
	container, err := di.Container()
	if err != nil {
		panic(err)
	}

	if err = container.Invoke(func(resource resource.Resource, inbound http.Inbound) error {
		// Initialize HTTP Server Routes
		inbound.Routes(resource.Server)

		// Start HTTP Server
		address := fmt.Sprintf("%s:%d", resource.ServerConfig.Host, resource.ServerConfig.Port)
		if err := resource.Server.Http.Listen(address); err != nil {
			return fmt.Errorf("failed to start HTTP server: %s", err)
		}

		return nil
	}); err != nil {
		panic(err)
	}
}
