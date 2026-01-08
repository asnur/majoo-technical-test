package http

import (
	_ "github.com/asnur/majoo-technical-test/docs" // swagger docs
	"github.com/asnur/majoo-technical-test/pkg/middleware"
	"github.com/asnur/majoo-technical-test/pkg/resource/injection"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"
)

func (i Inbound) Routes(is injection.Server) {
	// Init Server
	s := is.Http

	// Swagger route
	s.Get("/swagger/*", swagger.HandlerDefault)

	// Logger Middleware
	s.Use(logger.New())

	service := s.Group("majoo-blog")
	v1 := service.Group("v1")

	// Auth Routes
	authRoutes := v1.Group("auth")
	authRoutes.Post("/register", i.Auth.Register)
	authRoutes.Post("/login", i.Auth.Login)
	authRoutes.Post("/refresh-token", i.Auth.RefreshToken)

	// Articles Routes
	articlesRoutes := v1.Group("articles", middleware.AuthMiddleware(i.Articles.Usecase.Shared))
	articlesRoutes.Get("/", i.Articles.GetAll)
	articlesRoutes.Get("/author", i.Articles.GetByAuthor)
	articlesRoutes.Get("/:id", i.Articles.Get)
	articlesRoutes.Post("/", i.Articles.Create)
	articlesRoutes.Put("/:id", i.Articles.Update)
	articlesRoutes.Delete("/:id", i.Articles.Delete)
}
