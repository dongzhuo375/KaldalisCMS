package v1

import (
	"KaldalisCMS/internal/api/errorx"
	"KaldalisCMS/internal/api/v1/dto"
	"KaldalisCMS/internal/core"
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CategoryAPI serves category CRUD endpoints. Visibility 与 TagAPI 一致。
type CategoryAPI struct {
	service core.CategoryService
}

func NewCategoryAPI(service core.CategoryService) *CategoryAPI {
	return &CategoryAPI{service: service}
}

func (api *CategoryAPI) RegisterPublicRoutes(rg *gin.RouterGroup) {
	rg.GET("/categories", api.List)
	rg.GET("/categories/:id", api.GetByID)
}

func (api *CategoryAPI) RegisterAdminRoutes(rg *gin.RouterGroup) {
	rg.POST("/categories", api.Create)
	rg.PUT("/categories/:id", api.Update)
	rg.DELETE("/categories/:id", api.Delete)
}

// List returns all categories.
// @Summary List categories
// @Tags categories
// @Produce json
// @Success 200 {array} dto.CategoryResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Router /categories [get]
func (api *CategoryAPI) List(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	categories, err := api.service.GetAll(ctx)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "list categories timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusOK, dto.ToCategoryListResponse(categories))
}

// GetByID returns a single category by ID.
// @Summary Get category by ID
// @Tags categories
// @Produce json
// @Param id path int true "category id"
// @Success 200 {object} dto.CategoryResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Router /categories/{id} [get]
func (api *CategoryAPI) GetByID(c *gin.Context) {
	id, ok := parseCategoryID(c)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	category, err := api.service.GetByID(ctx, id)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "get category timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusNotFound, nil)
		return
	}
	c.JSON(http.StatusOK, dto.ToCategoryResponse(category))
}

// Create creates a new category (admin only).
// @Summary Create category
// @Tags categories
// @Accept json
// @Produce json
// @Param body body dto.CreateCategoryRequest true "create category payload"
// @Success 201 {object} dto.CategoryResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Security CookieAuth
// @Security CSRFToken
// @Router /categories [post]
func (api *CategoryAPI) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorx.RespondValidationError(c, "invalid request body", map[string]any{"reason": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	created, err := api.service.Create(ctx, req.ToEntity())
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "create category timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusCreated, dto.ToCategoryResponse(created))
}

// Update updates a category's mutable fields (admin only). Slug 不可变。
// @Summary Update category
// @Tags categories
// @Accept json
// @Produce json
// @Param id path int true "category id"
// @Param body body dto.UpdateCategoryRequest true "update category payload"
// @Success 200 {object} dto.CategoryResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Security CookieAuth
// @Security CSRFToken
// @Router /categories/{id} [put]
func (api *CategoryAPI) Update(c *gin.Context) {
	id, ok := parseCategoryID(c)
	if !ok {
		return
	}
	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorx.RespondValidationError(c, "invalid request body", map[string]any{"reason": err.Error()})
		return
	}

	patch := req.ToEntity()
	patch.ID = id

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	updated, err := api.service.Update(ctx, patch)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "update category timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusOK, dto.ToCategoryResponse(updated))
}

// Delete removes a category by ID (admin only).
// @Summary Delete category
// @Tags categories
// @Produce json
// @Param id path int true "category id"
// @Success 200 {object} dto.MessageResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Security CookieAuth
// @Security CSRFToken
// @Router /categories/{id} [delete]
func (api *CategoryAPI) Delete(c *gin.Context) {
	id, ok := parseCategoryID(c)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := api.service.Delete(ctx, id); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "delete category timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	errorx.RespondMessage(c, http.StatusOK, "category deleted")
}

func parseCategoryID(c *gin.Context) (uint, bool) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		errorx.RespondValidationError(c, "invalid category id", map[string]any{"field": "id"})
		return 0, false
	}
	return uint(id64), true
}
