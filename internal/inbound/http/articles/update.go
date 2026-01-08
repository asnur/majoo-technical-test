package articles

import (
	ibModel "github.com/asnur/majoo-technical-test/internal/inbound/http/model/article"
	_ "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// Update godoc
// @Summary Update article
// @Description Update an existing article by ID
// @Tags Articles
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "Article ID"
// @Param request body ibModel.UpdateRequest true "Update article request"
// @Success 200 {object} utils.Responses{data=article.ArticleUpdateResponse} "Article updated successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Unauthorized"
// @Failure 404 {object} utils.Responses{error=utils.Error} "Article not found"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/articles/{id} [put]
func (c *Controller) Update(fCtx *fiber.Ctx) error {
	var req ibModel.UpdateRequest
	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	resp, err := c.Usecase.Articles.Update(fCtx.Context(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to update article", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Article updated successfully", resp, nil)
}
