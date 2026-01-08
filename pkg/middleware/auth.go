package middleware

import (
	shared "github.com/asnur/majoo-technical-test/internal/usecase/shared"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// AuthMiddleware creates JWT authentication middleware
func AuthMiddleware(sharedUseCase shared.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract token from Authorization header
		token, err := utils.ExtractTokenFromHeader(c)
		if err != nil {
			return utils.Response(c, fiber.StatusUnauthorized, "Unauthorized", nil, err)
		}

		// Validate token and get claims
		claims, err := sharedUseCase.ValidateTokenAndGetClaims(c.UserContext(), token)
		if err != nil {
			return utils.Response(c, fiber.StatusUnauthorized, "Invalid token", nil, err)
		}

		// Store user information in context
		c.Locals("user_id", claims.Data.UserId)
		c.Locals("user_claims", claims)
		c.Locals("token", token)

		return c.Next()
	}
}
