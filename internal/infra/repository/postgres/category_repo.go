package repository

import (
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
	"KaldalisCMS/internal/infra/model"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// --- Mapper Functions ---

func categoryToEntity(m model.Category) entity.Category {
	return entity.Category{
		ID:   m.ID,
		Name: m.Name,
		Slug: m.Slug,
	}
}

func categoryToModel(e entity.Category) model.Category {
	return model.Category{
		ID:   e.ID,
		Name: e.Name,
		Slug: e.Slug,
	}
}

func categoriesToEntities(categoryModels []model.Category) []entity.Category {
	out := make([]entity.Category, len(categoryModels))
	for i, m := range categoryModels {
		out[i] = categoryToEntity(m)
	}
	return out
}

type CategoryRepository struct {
	db *gorm.DB
}

var _ core.CategoryRepository = (*CategoryRepository)(nil)

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, category entity.Category) (entity.Category, error) {
	categoryModel := categoryToModel(category)
	if err := r.db.WithContext(ctx).Create(&categoryModel).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return entity.Category{}, core.ErrDuplicate
		}
		return entity.Category{}, fmt.Errorf("category_repository.Create: %w", err)
	}
	return categoryToEntity(categoryModel), nil
}

func (r *CategoryRepository) GetAll(ctx context.Context) ([]entity.Category, error) {
	var categoryModels []model.Category
	if err := r.db.WithContext(ctx).Find(&categoryModels).Error; err != nil {
		return nil, fmt.Errorf("category_repository.GetAll: %w", err)
	}
	return categoriesToEntities(categoryModels), nil
}

func (r *CategoryRepository) GetByID(ctx context.Context, id uint) (entity.Category, error) {
	var categoryModel model.Category
	if err := r.db.WithContext(ctx).First(&categoryModel, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Category{}, core.ErrNotFound
		}
		return entity.Category{}, fmt.Errorf("category_repository.GetByID: %w", err)
	}
	return categoryToEntity(categoryModel), nil
}

func (r *CategoryRepository) GetByName(ctx context.Context, name string) (entity.Category, error) {
	var categoryModel model.Category
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&categoryModel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Category{}, core.ErrNotFound
		}
		return entity.Category{}, fmt.Errorf("category_repository.GetByName: %w", err)
	}
	return categoryToEntity(categoryModel), nil
}

func (r *CategoryRepository) IsSlugExists(ctx context.Context, slug string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Category{}).Where("slug = ?", slug).Count(&count).Error; err != nil {
		return false, fmt.Errorf("category_repository.IsSlugExists: %w", err)
	}
	return count > 0, nil
}

func (r *CategoryRepository) Update(ctx context.Context, category entity.Category) (entity.Category, error) {
	if category.ID == 0 {
		return entity.Category{}, core.ErrInvalidInput
	}

	updates := map[string]any{}
	if category.Name != "" {
		updates["name"] = category.Name
	}
	if category.Slug != "" {
		updates["slug"] = category.Slug
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, category.ID)
	}

	res := r.db.WithContext(ctx).Model(&model.Category{}).Where("id = ?", category.ID).Updates(updates)
	if res.Error != nil {
		var pgErr *pgconn.PgError
		if errors.As(res.Error, &pgErr) && pgErr.Code == "23505" {
			return entity.Category{}, core.ErrDuplicate
		}
		return entity.Category{}, fmt.Errorf("category_repository.Update: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return entity.Category{}, core.ErrNotFound
	}
	return r.GetByID(ctx, category.ID)
}

func (r *CategoryRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Category{}, id)
	if res.Error != nil {
		return fmt.Errorf("category_repository.Delete: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return core.ErrNotFound
	}
	return nil
}
