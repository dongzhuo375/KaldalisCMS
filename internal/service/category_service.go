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

// categoryService implements core.CategoryService.
type categoryService struct {
	repo core.CategoryRepository
}

// NewCategoryService creates a CategoryService.
func NewCategoryService(repo core.CategoryRepository) core.CategoryService {
	return &categoryService{repo: repo}
}

// Create creates a new category.
//
// Slug 行为同 tag：用户种子或 Name 派生 + -N 重试。
func (s *categoryService) Create(ctx context.Context, category entity.Category) (entity.Category, error) {
	category.Name = strings.TrimSpace(category.Name)
	if category.Name == "" {
		return entity.Category{}, core.ErrInvalidInput
	}

	existing, err := s.repo.GetByName(ctx, category.Name)
	switch {
	case err == nil:
		if existing.ID != 0 {
			return entity.Category{}, core.ErrDuplicate
		}
	case errors.Is(err, core.ErrNotFound):
		// ok
	default:
		return entity.Category{}, normalizeServiceErrorWithOpMsg("category.create.lookup", "check existing category by name failed", err)
	}

	seed := strings.TrimSpace(category.Slug)
	if seed == "" {
		seed = category.Name
	}
	initialSlug := slug.Make(seed)
	if initialSlug == "" {
		return entity.Category{}, fmt.Errorf("%w: name cannot generate a valid slug", core.ErrInvalidInput)
	}
	finalSlug, err := generateUniqueSlug(ctx, s.repo.IsSlugExists, "category", initialSlug)
	if err != nil {
		return entity.Category{}, err
	}
	category.Slug = finalSlug

	created, err := s.repo.Create(ctx, category)
	if err != nil {
		return entity.Category{}, normalizeServiceErrorWithOpMsg("category.create", "create category failed", err)
	}
	return created, nil
}

// GetAll returns all categories.
func (s *categoryService) GetAll(ctx context.Context) ([]entity.Category, error) {
	categories, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, normalizeServiceErrorWithOpMsg("category.list", "list categories failed", err)
	}
	return categories, nil
}

// GetByID returns a category by ID.
func (s *categoryService) GetByID(ctx context.Context, id uint) (entity.Category, error) {
	if id == 0 {
		return entity.Category{}, core.ErrInvalidInput
	}
	category, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return entity.Category{}, normalizeServiceErrorWithOpMsg("category.get_by_id", "get category by id failed", err)
	}
	return category, nil
}

// GetByName returns a category by name.
func (s *categoryService) GetByName(ctx context.Context, name string) (entity.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return entity.Category{}, core.ErrInvalidInput
	}
	category, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return entity.Category{}, normalizeServiceErrorWithOpMsg("category.get_by_name", "get category by name failed", err)
	}
	return category, nil
}

// Update updates a category. Slug 不可变（URL 稳定性，与 Post/Tag 一致）。
func (s *categoryService) Update(ctx context.Context, category entity.Category) (entity.Category, error) {
	if category.ID == 0 {
		return entity.Category{}, core.ErrInvalidInput
	}
	if category.Name != "" {
		category.Name = strings.TrimSpace(category.Name)
		if category.Name == "" {
			return entity.Category{}, core.ErrInvalidInput
		}
	}
	category.Slug = ""

	updated, err := s.repo.Update(ctx, category)
	if err != nil {
		return entity.Category{}, normalizeServiceErrorWithOpMsg("category.update", "update category failed", err)
	}
	return updated, nil
}

// Delete deletes a category by ID.
func (s *categoryService) Delete(ctx context.Context, id uint) error {
	if id == 0 {
		return core.ErrInvalidInput
	}
	return normalizeServiceErrorWithOpMsg("category.delete", "delete category failed", s.repo.Delete(ctx, id))
}
