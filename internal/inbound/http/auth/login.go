package auth

import (
	ibModel "github.com/asnur/majoo-technical-test/internal/inbound/http/model/auth"
	_ "github.com/asnur/majoo-technical-test/internal/usecase/model/user"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// Login godoc
// @Summary User login
// @Description Authenticate user with email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body ibModel.LoginRequest true "Login request"
// @Success 200 {object} utils.Responses{data=user.UserLoginResponse} "Login successful"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Invalid credentials"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/auth/login [post]
func (c *Controller) Login(fCtx *fiber.Ctx) error {
	var req ibModel.LoginRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	resp, err := c.Usecase.User.Login(fCtx.Context(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Login failed", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Login successful", resp, nil)
}
