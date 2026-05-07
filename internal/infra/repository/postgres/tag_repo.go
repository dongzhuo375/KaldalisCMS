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

func tagToEntity(m model.Tag) entity.Tag {
	return entity.Tag{
		ID:   m.ID,
		Name: m.Name,
		Slug: m.Slug,
	}
}

func tagToModel(e entity.Tag) model.Tag {
	return model.Tag{
		ID:   e.ID,
		Name: e.Name,
		Slug: e.Slug,
	}
}

func tagsToEntities(tagModels []model.Tag) []entity.Tag {
	out := make([]entity.Tag, len(tagModels))
	for i, m := range tagModels {
		out[i] = tagToEntity(m)
	}
	return out
}

type TagRepository struct {
	db *gorm.DB
}

var _ core.TagRepository = (*TagRepository)(nil)

func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) Create(ctx context.Context, tag entity.Tag) (entity.Tag, error) {
	tagModel := tagToModel(tag)
	if err := r.db.WithContext(ctx).Create(&tagModel).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return entity.Tag{}, core.ErrDuplicate
		}
		return entity.Tag{}, fmt.Errorf("tag_repository.Create: %w", err)
	}
	return tagToEntity(tagModel), nil
}

func (r *TagRepository) GetAll(ctx context.Context) ([]entity.Tag, error) {
	var tagModels []model.Tag
	if err := r.db.WithContext(ctx).Find(&tagModels).Error; err != nil {
		return nil, fmt.Errorf("tag_repository.GetAll: %w", err)
	}
	return tagsToEntities(tagModels), nil
}

func (r *TagRepository) GetByID(ctx context.Context, id uint) (entity.Tag, error) {
	var tagModel model.Tag
	if err := r.db.WithContext(ctx).First(&tagModel, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Tag{}, core.ErrNotFound
		}
		return entity.Tag{}, fmt.Errorf("tag_repository.GetByID: %w", err)
	}
	return tagToEntity(tagModel), nil
}

func (r *TagRepository) GetByName(ctx context.Context, name string) (entity.Tag, error) {
	var tagModel model.Tag
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&tagModel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Tag{}, core.ErrNotFound
		}
		return entity.Tag{}, fmt.Errorf("tag_repository.GetByName: %w", err)
	}
	return tagToEntity(tagModel), nil
}

func (r *TagRepository) IsSlugExists(ctx context.Context, slug string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Tag{}).Where("slug = ?", slug).Count(&count).Error; err != nil {
		return false, fmt.Errorf("tag_repository.IsSlugExists: %w", err)
	}
	return count > 0, nil
}

func (r *TagRepository) Update(ctx context.Context, tag entity.Tag) (entity.Tag, error) {
	if tag.ID == 0 {
		return entity.Tag{}, core.ErrInvalidInput
	}

	updates := map[string]any{}
	if tag.Name != "" {
		updates["name"] = tag.Name
	}
	if tag.Slug != "" {
		updates["slug"] = tag.Slug
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, tag.ID)
	}

	res := r.db.WithContext(ctx).Model(&model.Tag{}).Where("id = ?", tag.ID).Updates(updates)
	if res.Error != nil {
		var pgErr *pgconn.PgError
		if errors.As(res.Error, &pgErr) && pgErr.Code == "23505" {
			return entity.Tag{}, core.ErrDuplicate
		}
		return entity.Tag{}, fmt.Errorf("tag_repository.Update: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return entity.Tag{}, core.ErrNotFound
	}
	return r.GetByID(ctx, tag.ID)
}

func (r *TagRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Tag{}, id)
	if res.Error != nil {
		return fmt.Errorf("tag_repository.Delete: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return core.ErrNotFound
	}
	return nil
}
