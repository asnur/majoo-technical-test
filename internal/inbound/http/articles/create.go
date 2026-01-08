package articles

import (
	ibModel "github.com/asnur/majoo-technical-test/internal/inbound/http/model/article"
	_ "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// Create godoc
// @Summary Create new article
// @Description Create a new article with title, content and tags
// @Tags Articles
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body ibModel.CreateRequest true "Create article request"
// @Success 201 {object} utils.Responses{data=article.ArticleCreateResponse} "Article created successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Unauthorized"
// @Failure 404 {object} utils.Responses{error=utils.Error} "User not found"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/articles [post]
func (c *Controller) Create(fCtx *fiber.Ctx) error {
	var req ibModel.CreateRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get author ID from JWT token (assuming it's stored in context)
	authorID := fCtx.Locals("user_id").(int64)

	resp, err := c.Usecase.Articles.Create(fCtx.Context(), req.ToUcModel(authorID))
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to create article", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusCreated, "Article created successfully", resp, nil)
}
