package service

import (
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gosimple/slug"
)

// tagService implements core.TagService.
type tagService struct {
	repo core.TagRepository
}

// NewTagService creates a TagService.
func NewTagService(repo core.TagRepository) core.TagService {
	return &tagService{repo: repo}
}

// Create creates a new tag.
//
// Slug 行为：
//   - 用户提供非空 Slug 时，作为种子归一化（slug.Make）
//   - 否则从 Name 派生
//   - 冲突则用 -N 后缀重试
func (s *tagService) Create(ctx context.Context, tag entity.Tag) (entity.Tag, error) {
	tag.Name = strings.TrimSpace(tag.Name)
	if tag.Name == "" {
		return entity.Tag{}, core.ErrInvalidInput
	}

	existing, err := s.repo.GetByName(ctx, tag.Name)
	switch {
	case err == nil:
		if existing.ID != 0 {
			return entity.Tag{}, core.ErrDuplicate
		}
	case errors.Is(err, core.ErrNotFound):
		// ok
	default:
		return entity.Tag{}, normalizeServiceErrorWithOpMsg("tag.create.lookup", "check existing tag by name failed", err)
	}

	seed := strings.TrimSpace(tag.Slug)
	if seed == "" {
		seed = tag.Name
	}
	initialSlug := slug.Make(seed)
	if initialSlug == "" {
		return entity.Tag{}, fmt.Errorf("%w: name cannot generate a valid slug", core.ErrInvalidInput)
	}
	finalSlug, err := generateUniqueSlug(ctx, s.repo.IsSlugExists, "tag", initialSlug)
	if err != nil {
		return entity.Tag{}, err
	}
	tag.Slug = finalSlug

	created, err := s.repo.Create(ctx, tag)
	if err != nil {
		return entity.Tag{}, normalizeServiceErrorWithOpMsg("tag.create", "create tag failed", err)
	}
	return created, nil
}

// GetAll returns all tags.
func (s *tagService) GetAll(ctx context.Context) ([]entity.Tag, error) {
	tags, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, normalizeServiceErrorWithOpMsg("tag.list", "list tags failed", err)
	}
	return tags, nil
}

// GetByID returns a tag by ID.
func (s *tagService) GetByID(ctx context.Context, id uint) (entity.Tag, error) {
	if id == 0 {
		return entity.Tag{}, core.ErrInvalidInput
	}
	tag, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return entity.Tag{}, normalizeServiceErrorWithOpMsg("tag.get_by_id", "get tag by id failed", err)
	}
	return tag, nil
}

// GetByName returns a tag by name.
func (s *tagService) GetByName(ctx context.Context, name string) (entity.Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return entity.Tag{}, core.ErrInvalidInput
	}
	tag, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return entity.Tag{}, normalizeServiceErrorWithOpMsg("tag.get_by_name", "get tag by name failed", err)
	}
	return tag, nil
}

// Update updates a tag.
//
// Slug 不可变：URL 稳定性，沿用 Post 的设计。改 slug 请删除后重建。
func (s *tagService) Update(ctx context.Context, tag entity.Tag) (entity.Tag, error) {
	if tag.ID == 0 {
		return entity.Tag{}, core.ErrInvalidInput
	}
	if tag.Name != "" {
		tag.Name = strings.TrimSpace(tag.Name)
		if tag.Name == "" {
			return entity.Tag{}, core.ErrInvalidInput
		}
	}
	tag.Slug = ""

	updated, err := s.repo.Update(ctx, tag)
	if err != nil {
		return entity.Tag{}, normalizeServiceErrorWithOpMsg("tag.update", "update tag failed", err)
	}
	return updated, nil
}

// Delete deletes a tag by ID.
func (s *tagService) Delete(ctx context.Context, id uint) error {
	if id == 0 {
		return core.ErrInvalidInput
	}
	return normalizeServiceErrorWithOpMsg("tag.delete", "delete tag failed", s.repo.Delete(ctx, id))
}
