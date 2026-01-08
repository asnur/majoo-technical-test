package auth

import (
	ibModel "github.com/asnur/majoo-technical-test/internal/inbound/http/model/auth"
	_ "github.com/asnur/majoo-technical-test/internal/usecase/model/token"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// RefreshToken godoc
// @Summary Refresh access token
// @Description Get new access token using refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body ibModel.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} utils.Responses{data=token.RefreshTokenResponse} "Token refreshed successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Invalid token"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/auth/refresh-token [post]
func (c *Controller) RefreshToken(fCtx *fiber.Ctx) error {
	var req ibModel.RefreshTokenRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	resp, err := c.Usecase.Token.RefreshToken(fCtx.Context(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to refresh token", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Token refreshed successfully", resp, nil)
}
