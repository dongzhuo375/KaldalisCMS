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

// TagAPI serves tag CRUD endpoints.
//
// Visibility split:
//   - public read: GET /tags, GET /tags/:id（匿名也能读，由 Casbin 策略守门）
//   - admin write: POST/PUT/DELETE，由 protected group + Casbin admin 策略守门
type TagAPI struct {
	service core.TagService
}

func NewTagAPI(service core.TagService) *TagAPI {
	return &TagAPI{service: service}
}

// RegisterPublicRoutes 注册只读端点（挂在 public group 下）。
func (api *TagAPI) RegisterPublicRoutes(rg *gin.RouterGroup) {
	rg.GET("/tags", api.List)
	rg.GET("/tags/:id", api.GetByID)
}

// RegisterAdminRoutes 注册写端点（挂在 protected group 下）。
func (api *TagAPI) RegisterAdminRoutes(rg *gin.RouterGroup) {
	rg.POST("/tags", api.Create)
	rg.PUT("/tags/:id", api.Update)
	rg.DELETE("/tags/:id", api.Delete)
}

// List returns all tags.
// @Summary List tags
// @Tags tags
// @Produce json
// @Success 200 {array} dto.TagResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Router /tags [get]
func (api *TagAPI) List(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	tags, err := api.service.GetAll(ctx)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "list tags timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusOK, dto.ToTagListResponse(tags))
}

// GetByID returns a single tag by ID.
// @Summary Get tag by ID
// @Tags tags
// @Produce json
// @Param id path int true "tag id"
// @Success 200 {object} dto.TagResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Router /tags/{id} [get]
func (api *TagAPI) GetByID(c *gin.Context) {
	id, ok := parseTagID(c)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	tag, err := api.service.GetByID(ctx, id)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "get tag timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusNotFound, nil)
		return
	}
	c.JSON(http.StatusOK, dto.ToTagResponse(tag))
}

// Create creates a new tag (admin only).
// @Summary Create tag
// @Tags tags
// @Accept json
// @Produce json
// @Param body body dto.CreateTagRequest true "create tag payload"
// @Success 201 {object} dto.TagResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Security CookieAuth
// @Security CSRFToken
// @Router /tags [post]
func (api *TagAPI) Create(c *gin.Context) {
	var req dto.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorx.RespondValidationError(c, "invalid request body", map[string]any{"reason": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	created, err := api.service.Create(ctx, req.ToEntity())
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "create tag timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusCreated, dto.ToTagResponse(created))
}

// Update updates a tag's mutable fields (admin only). Slug 不可变。
// @Summary Update tag
// @Tags tags
// @Accept json
// @Produce json
// @Param id path int true "tag id"
// @Param body body dto.UpdateTagRequest true "update tag payload"
// @Success 200 {object} dto.TagResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Security CookieAuth
// @Security CSRFToken
// @Router /tags/{id} [put]
func (api *TagAPI) Update(c *gin.Context) {
	id, ok := parseTagID(c)
	if !ok {
		return
	}
	var req dto.UpdateTagRequest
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
			errorx.RespondTimeoutError(c, "update tag timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusOK, dto.ToTagResponse(updated))
}

// Delete removes a tag by ID (admin only).
// @Summary Delete tag
// @Tags tags
// @Produce json
// @Param id path int true "tag id"
// @Success 200 {object} dto.MessageResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Failure 504 {object} dto.ErrorResponse
// @Security CookieAuth
// @Security CSRFToken
// @Router /tags/{id} [delete]
func (api *TagAPI) Delete(c *gin.Context) {
	id, ok := parseTagID(c)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := api.service.Delete(ctx, id); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			errorx.RespondTimeoutError(c, "delete tag timed out")
			return
		}
		errorx.RespondErrorByCore(c, err, http.StatusInternalServerError, nil)
		return
	}
	errorx.RespondMessage(c, http.StatusOK, "tag deleted")
}

func parseTagID(c *gin.Context) (uint, bool) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		errorx.RespondValidationError(c, "invalid tag id", map[string]any{"field": "id"})
		return 0, false
	}
	return uint(id64), true
}
