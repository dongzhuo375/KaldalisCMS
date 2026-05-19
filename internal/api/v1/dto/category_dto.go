package dto

import "KaldalisCMS/internal/core/entity"

// CreateCategoryRequest defines the request body for creating a category.
//
// Slug 可选——留空则由 service 从 Name 派生；提供时作为种子。
type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required,min=1,max=50"`
	Slug string `json:"slug" binding:"omitempty,max=80"`
}

func (r *CreateCategoryRequest) ToEntity() entity.Category {
	return entity.Category{Name: r.Name, Slug: r.Slug}
}

// UpdateCategoryRequest defines the request body for updating a category.
//
// Slug 不可变（URL 稳定性）。
type UpdateCategoryRequest struct {
	Name *string `json:"name" binding:"omitempty,min=1,max=50"`
}

func (r *UpdateCategoryRequest) ToEntity() entity.Category {
	c := entity.Category{}
	if r.Name != nil {
		c.Name = *r.Name
	}
	return c
}

// CategoryResponse is the DTO for returning category info.
type CategoryResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func ToCategoryResponse(category entity.Category) CategoryResponse {
	return CategoryResponse{ID: category.ID, Name: category.Name, Slug: category.Slug}
}

func ToCategoryListResponse(categories []entity.Category) []CategoryResponse {
	if len(categories) == 0 {
		return []CategoryResponse{}
	}
	res := make([]CategoryResponse, len(categories))
	for i, c := range categories {
		res[i] = ToCategoryResponse(c)
	}
	return res
}
