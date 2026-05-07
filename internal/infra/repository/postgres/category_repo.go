package repository

import (
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
	"context"
	"strings"
	"sync"
)

// InMemoryCategoryRepository is a temporary repository implementation for tests/smoke runs.
//
// NOTE: This is NOT intended for production use.
type InMemoryCategoryRepository struct {
	mu     sync.RWMutex
	nextID uint
	byID   map[uint]entity.Category
}

var _ core.CategoryRepository = (*InMemoryCategoryRepository)(nil)

func NewInMemoryCategoryRepository() *InMemoryCategoryRepository {
	return &InMemoryCategoryRepository{
		nextID: 1,
		byID:   make(map[uint]entity.Category),
	}
}

func (r *InMemoryCategoryRepository) Create(ctx context.Context, category entity.Category) (entity.Category, error) {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	category.Name = strings.TrimSpace(category.Name)
	if category.Name == "" {
		return entity.Category{}, core.ErrInvalidInput
	}
	category.Slug = strings.TrimSpace(category.Slug)

	for _, existing := range r.byID {
		if strings.EqualFold(existing.Name, category.Name) {
			return entity.Category{}, core.ErrDuplicate
		}
		if category.Slug != "" && existing.Slug == category.Slug {
			return entity.Category{}, core.ErrDuplicate
		}
	}

	category.ID = r.nextID
	r.nextID++
	r.byID[category.ID] = category
	return category, nil
}

func (r *InMemoryCategoryRepository) GetAll(ctx context.Context) ([]entity.Category, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()

	res := make([]entity.Category, 0, len(r.byID))
	for _, c := range r.byID {
		res = append(res, c)
	}
	return res, nil
}

func (r *InMemoryCategoryRepository) GetByID(ctx context.Context, id uint) (entity.Category, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.byID[id]
	if !ok {
		return entity.Category{}, core.ErrNotFound
	}
	return c, nil
}

func (r *InMemoryCategoryRepository) IsSlugExists(ctx context.Context, slug string) (bool, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()

	if slug == "" {
		return false, nil
	}
	for _, c := range r.byID {
		if c.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}

func (r *InMemoryCategoryRepository) GetByName(ctx context.Context, name string) (entity.Category, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()

	name = strings.TrimSpace(name)
	if name == "" {
		return entity.Category{}, core.ErrInvalidInput
	}
	for _, c := range r.byID {
		if strings.EqualFold(c.Name, name) {
			return c, nil
		}
	}
	return entity.Category{}, core.ErrNotFound
}

func (r *InMemoryCategoryRepository) Update(ctx context.Context, category entity.Category) (entity.Category, error) {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	if category.ID == 0 {
		return entity.Category{}, core.ErrInvalidInput
	}

	existing, ok := r.byID[category.ID]
	if !ok {
		return entity.Category{}, core.ErrNotFound
	}

	if category.Name != "" {
		name := strings.TrimSpace(category.Name)
		if name == "" {
			return entity.Category{}, core.ErrInvalidInput
		}

		for id, c := range r.byID {
			if id != category.ID && strings.EqualFold(c.Name, name) {
				return entity.Category{}, core.ErrDuplicate
			}
		}

		existing.Name = name
	}

	r.byID[category.ID] = existing
	return existing, nil
}

func (r *InMemoryCategoryRepository) Delete(ctx context.Context, id uint) error {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.byID[id]; !ok {
		return core.ErrNotFound
	}
	delete(r.byID, id)
	return nil
}
