package dto

import "KaldalisCMS/internal/core/entity"

// CreateTagRequest defines the request body for creating a tag.
//
// Slug 可选——留空则由 service 从 Name 派生；提供时作为种子，service 会归一化并保证唯一。
type CreateTagRequest struct {
	Name string `json:"name" binding:"required,min=1,max=50"`
	Slug string `json:"slug" binding:"omitempty,max=80"`
}

func (r *CreateTagRequest) ToEntity() entity.Tag {
	return entity.Tag{Name: r.Name, Slug: r.Slug}
}

// UpdateTagRequest defines the request body for updating a tag.
//
// Slug 不可变（URL 稳定性，与 Post 一致），故不接收 slug 字段。
type UpdateTagRequest struct {
	Name *string `json:"name" binding:"omitempty,min=1,max=50"`
}

func (r *UpdateTagRequest) ToEntity() entity.Tag {
	t := entity.Tag{}
	if r.Name != nil {
		t.Name = *r.Name
	}
	return t
}

// TagResponse is the DTO for returning tag info.
type TagResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func ToTagResponse(tag entity.Tag) TagResponse {
	return TagResponse{ID: tag.ID, Name: tag.Name, Slug: tag.Slug}
}

func ToTagListResponse(tags []entity.Tag) []TagResponse {
	if len(tags) == 0 {
		return []TagResponse{}
	}
	res := make([]TagResponse, len(tags))
	for i, t := range tags {
		res[i] = ToTagResponse(t)
	}
	return res
}
