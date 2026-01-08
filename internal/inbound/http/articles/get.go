package articles

import (
	ibModel "github.com/asnur/majoo-technical-test/internal/inbound/http/model/article"
	_ "github.com/asnur/majoo-technical-test/internal/usecase/model/article"
	pkgErr "github.com/asnur/majoo-technical-test/pkg/errors"
	"github.com/asnur/majoo-technical-test/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// Get godoc
// @Summary Get article by ID
// @Description Get a specific article by its ID
// @Tags Articles
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "Article ID"
// @Success 200 {object} utils.Responses{data=article.ArticleGetResponse} "Article retrieved successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Unauthorized"
// @Failure 404 {object} utils.Responses{error=utils.Error} "Article not found"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/articles/{id} [get]
func (c *Controller) Get(fCtx *fiber.Ctx) error {
	var req ibModel.ArticleGetRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	resp, err := c.Usecase.Articles.Get(fCtx.Context(), req.ToUcModel())
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to get article", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Article retrieved successfully", resp, nil)
}

// GetAll godoc
// @Summary Get all articles
// @Description Get list of all articles with pagination
// @Tags Articles
// @Accept json
// @Produce json
// @Security Bearer
// @Param limit query int false "Limit number of results" default(10)
// @Param page query int false "Page number" default(1)
// @Success 200 {object} utils.Responses{data=article.ArticleListResponse} "Articles retrieved successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Unauthorized"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/articles [get]
func (c *Controller) GetAll(fCtx *fiber.Ctx) error {
	var req ibModel.ArticleGetListRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	resp, err := c.Usecase.Articles.GetAll(fCtx.Context(), req.ToUcModel(nil))
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to get articles", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Articles retrieved successfully", resp, nil)
}

// GetByAuthor godoc
// @Summary Get articles by current user
// @Description Get list of articles created by the authenticated user
// @Tags Articles
// @Accept json
// @Produce json
// @Security Bearer
// @Param limit query int false "Limit number of results" default(10)
// @Param page query int false "Page number" default(1)
// @Success 200 {object} utils.Responses{data=article.ArticleListResponse} "Articles retrieved successfully"
// @Failure 400 {object} utils.Responses{error=utils.Error} "Invalid request"
// @Failure 401 {object} utils.Responses{error=utils.Error} "Unauthorized"
// @Failure 404 {object} utils.Responses{error=utils.Error} "User not found"
// @Failure 500 {object} utils.Responses{error=utils.Error} "Internal server error"
// @Router /majoo-blog/v1/articles/author [get]
func (c *Controller) GetByAuthor(fCtx *fiber.Ctx) error {
	var req ibModel.ArticleGetListRequest

	if err := utils.ParseAndValidate(fCtx, &req); err != nil {
		return utils.Response(fCtx, fiber.StatusBadRequest, "Invalid request", nil, err)
	}

	// Get User ID from Locals
	userID := fCtx.Locals("user_id").(int64)

	resp, err := c.Usecase.Articles.GetByAuthor(fCtx.Context(), req.ToUcModel(&userID))
	if err != nil {
		status, err := pkgErr.NewErrorResponse(err)
		return utils.Response(fCtx, status, "Failed to get articles by author", nil, err)
	}

	return utils.Response(fCtx, fiber.StatusOK, "Articles retrieved successfully", resp, nil)
}
