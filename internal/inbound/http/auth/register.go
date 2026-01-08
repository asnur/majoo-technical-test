package auth

import (
	ibModel "github.com/asnur/majoo-technical-test/internal/inbound/http/model/auth"
	_ "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// Register godoc
// @Summary User registration
// @Description Create a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body ibModel.RegisterRequest true "Register request"
// @Success 201 {object} utils.Responses{data=user.UserRegisterResponse} "User registered successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/auth/register [post]
func (c *Controller) Register(fCtx *fiber.Ctx) error {
	var req ibModel.RegisterRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	resp, err := c.Usecase.User.Register(fCtx.Context(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to register user", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusCreated, "User registered successfully", resp, nil)
}
