package articles

import (
	ibModel "github.com/asnur/majoo-technical-test/internal/inbound/http/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	_ "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// Delete godoc
// @Summary Delete article
// @Description Delete an article by ID
// @Tags Articles
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "Article ID"
// @Success 200 {object} utils.Responses{data=article.ArticleDeleteResponse} "Article deleted successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Unauthorized"
// @Failure 404 {object} utils.Responses{error=utils.Error} "Article not found"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/articles/{id} [delete]
func (c *Controller) Delete(fCtx *fiber.Ctx) error {
	var req ibModel.ArticleDeleteRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request body", nil, err)
	}

	resp, err := c.Usecase.Articles.Delete(fCtx.Context(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to delete article", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Article deleted successfully", resp, nil)
}
