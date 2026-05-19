package service

import (
	"context"
	"errors"
	"testing"

	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
)

type fakeCategoryRepo struct {
	createFn       func(ctx context.Context, c entity.Category) (entity.Category, error)
	getAllFn       func(ctx context.Context) ([]entity.Category, error)
	getByIDFn      func(ctx context.Context, id uint) (entity.Category, error)
	getByNameFn    func(ctx context.Context, name string) (entity.Category, error)
	isSlugExistsFn func(ctx context.Context, slug string) (bool, error)
	updateFn       func(ctx context.Context, c entity.Category) (entity.Category, error)
	deleteFn       func(ctx context.Context, id uint) error
}

func (f *fakeCategoryRepo) Create(ctx context.Context, c entity.Category) (entity.Category, error) {
	return f.createFn(ctx, c)
}
func (f *fakeCategoryRepo) GetAll(ctx context.Context) ([]entity.Category, error) {
	return f.getAllFn(ctx)
}
func (f *fakeCategoryRepo) GetByID(ctx context.Context, id uint) (entity.Category, error) {
	return f.getByIDFn(ctx, id)
}
func (f *fakeCategoryRepo) GetByName(ctx context.Context, name string) (entity.Category, error) {
	return f.getByNameFn(ctx, name)
}
func (f *fakeCategoryRepo) IsSlugExists(ctx context.Context, slug string) (bool, error) {
	if f.isSlugExistsFn == nil {
		return false, nil
	}
	return f.isSlugExistsFn(ctx, slug)
}
func (f *fakeCategoryRepo) Update(ctx context.Context, c entity.Category) (entity.Category, error) {
	return f.updateFn(ctx, c)
}
func (f *fakeCategoryRepo) Delete(ctx context.Context, id uint) error { return f.deleteFn(ctx, id) }

func TestCategoryService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("empty name rejected", func(t *testing.T) {
		svc := NewCategoryService(&fakeCategoryRepo{})
		_, err := svc.Create(ctx, entity.Category{Name: "   "})
		if !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("want ErrInvalidInput, got %v", err)
		}
	})

	t.Run("duplicate rejected", func(t *testing.T) {
		repo := &fakeCategoryRepo{
			getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
				return entity.Category{ID: 7, Name: name}, nil
			},
		}
		svc := NewCategoryService(repo)
		_, err := svc.Create(ctx, entity.Category{Name: "tech"})
		if !errors.Is(err, core.ErrDuplicate) {
			t.Fatalf("want ErrDuplicate, got %v", err)
		}
	})

	t.Run("creates when not exists", func(t *testing.T) {
		called := false
		repo := &fakeCategoryRepo{
			getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
				return entity.Category{}, core.ErrNotFound
			},
			createFn: func(ctx context.Context, c entity.Category) (entity.Category, error) {
				called = true
				c.ID = 1
				return c, nil
			},
		}
		svc := NewCategoryService(repo)
		got, err := svc.Create(ctx, entity.Category{Name: "  tech "})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !called {
			t.Fatal("repo.Create was not called")
		}
		if got.Name != "tech" {
			t.Fatalf("name not trimmed: %q", got.Name)
		}
		if got.ID != 1 {
			t.Fatalf("want ID 1, got %d", got.ID)
		}
	})

	t.Run("lookup repo error normalized", func(t *testing.T) {
		repo := &fakeCategoryRepo{
			getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
				return entity.Category{}, errors.New("db boom")
			},
		}
		svc := NewCategoryService(repo)
		_, err := svc.Create(ctx, entity.Category{Name: "tech"})
		if !errors.Is(err, core.ErrInternalError) {
			t.Fatalf("want ErrInternalError, got %v", err)
		}
	})
}

func TestCategoryService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("zero id invalid", func(t *testing.T) {
		svc := NewCategoryService(&fakeCategoryRepo{})
		_, err := svc.GetByID(ctx, 0)
		if !errors.Is(err, core.ErrInvalidInput) {
			t.Fatalf("want ErrInvalidInput, got %v", err)
		}
	})

	t.Run("not found propagated", func(t *testing.T) {
		repo := &fakeCategoryRepo{
			getByIDFn: func(ctx context.Context, id uint) (entity.Category, error) {
				return entity.Category{}, core.ErrNotFound
			},
		}
		svc := NewCategoryService(repo)
		_, err := svc.GetByID(ctx, 9)
		if !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		repo := &fakeCategoryRepo{
			getByIDFn: func(ctx context.Context, id uint) (entity.Category, error) {
				return entity.Category{ID: id, Name: "tech"}, nil
			},
		}
		got, err := NewCategoryService(repo).GetByID(ctx, 3)
		if err != nil || got.ID != 3 {
			t.Fatalf("unexpected: %+v %v", got, err)
		}
	})
}

func TestCategoryService_GetByName(t *testing.T) {
	ctx := context.Background()
	svc := NewCategoryService(&fakeCategoryRepo{})
	if _, err := svc.GetByName(ctx, "  "); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}

	repo := &fakeCategoryRepo{getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
		return entity.Category{Name: name}, nil
	}}
	got, err := NewCategoryService(repo).GetByName(ctx, " tech ")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "tech" {
		t.Fatalf("name not trimmed before lookup: %q", got.Name)
	}
}

func TestCategoryService_Update(t *testing.T) {
	ctx := context.Background()

	if _, err := NewCategoryService(&fakeCategoryRepo{}).Update(ctx, entity.Category{}); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput for zero id, got %v", err)
	}

	repo := &fakeCategoryRepo{updateFn: func(ctx context.Context, c entity.Category) (entity.Category, error) {
		return c, nil
	}}
	got, err := NewCategoryService(repo).Update(ctx, entity.Category{ID: 1, Name: "  tech "})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "tech" {
		t.Fatalf("name not trimmed: %q", got.Name)
	}
}

func TestCategoryService_Delete(t *testing.T) {
	ctx := context.Background()
	if err := NewCategoryService(&fakeCategoryRepo{}).Delete(ctx, 0); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}

	var deleted uint
	repo := &fakeCategoryRepo{deleteFn: func(ctx context.Context, id uint) error {
		deleted = id
		return nil
	}}
	if err := NewCategoryService(repo).Delete(ctx, 5); err != nil {
		t.Fatal(err)
	}
	if deleted != 5 {
		t.Fatalf("want id 5, got %d", deleted)
	}
}

func TestCategoryService_GetAll(t *testing.T) {
	ctx := context.Background()
	repo := &fakeCategoryRepo{getAllFn: func(ctx context.Context) ([]entity.Category, error) {
		return []entity.Category{{ID: 1}, {ID: 2}}, nil
	}}
	got, err := NewCategoryService(repo).GetAll(ctx)
	if err != nil || len(got) != 2 {
		t.Fatalf("unexpected: %+v %v", got, err)
	}
}

func TestCategoryService_Create_SlugDerivedFromName(t *testing.T) {
	ctx := context.Background()
	var seen entity.Category
	repo := &fakeCategoryRepo{
		getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
			return entity.Category{}, core.ErrNotFound
		},
		createFn: func(ctx context.Context, c entity.Category) (entity.Category, error) {
			seen = c
			c.ID = 1
			return c, nil
		},
	}
	got, err := NewCategoryService(repo).Create(ctx, entity.Category{Name: "Tech News"})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if got.Slug != "tech-news" {
		t.Fatalf("want slug 'tech-news', got %q", got.Slug)
	}
	if seen.Slug != "tech-news" {
		t.Fatalf("repo.Create not called with derived slug, got %q", seen.Slug)
	}
}

func TestCategoryService_Create_SlugSeedNormalized(t *testing.T) {
	ctx := context.Background()
	repo := &fakeCategoryRepo{
		getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
			return entity.Category{}, core.ErrNotFound
		},
		createFn: func(ctx context.Context, c entity.Category) (entity.Category, error) {
			return c, nil
		},
	}
	got, err := NewCategoryService(repo).Create(ctx, entity.Category{Name: "Tech News", Slug: "  Hello World  "})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if got.Slug != "hello-world" {
		t.Fatalf("want 'hello-world', got %q", got.Slug)
	}
}

func TestCategoryService_Create_SlugCollisionRetry(t *testing.T) {
	ctx := context.Background()
	taken := map[string]bool{"tech": true, "tech-1": true}
	repo := &fakeCategoryRepo{
		getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
			return entity.Category{}, core.ErrNotFound
		},
		isSlugExistsFn: func(ctx context.Context, slug string) (bool, error) {
			return taken[slug], nil
		},
		createFn: func(ctx context.Context, c entity.Category) (entity.Category, error) {
			return c, nil
		},
	}
	got, err := NewCategoryService(repo).Create(ctx, entity.Category{Name: "tech"})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if got.Slug != "tech-2" {
		t.Fatalf("want 'tech-2', got %q", got.Slug)
	}
}

func TestCategoryService_Create_NameYieldsEmptySlug(t *testing.T) {
	ctx := context.Background()
	repo := &fakeCategoryRepo{
		getByNameFn: func(ctx context.Context, name string) (entity.Category, error) {
			return entity.Category{}, core.ErrNotFound
		},
	}
	_, err := NewCategoryService(repo).Create(ctx, entity.Category{Name: "---"})
	if !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}
}

func TestCategoryService_Update_IgnoresSlug(t *testing.T) {
	ctx := context.Background()
	var seen entity.Category
	repo := &fakeCategoryRepo{updateFn: func(ctx context.Context, c entity.Category) (entity.Category, error) {
		seen = c
		return c, nil
	}}
	_, err := NewCategoryService(repo).Update(ctx, entity.Category{ID: 1, Name: "tech", Slug: "should-be-ignored"})
	if err != nil {
		t.Fatal(err)
	}
	if seen.Slug != "" {
		t.Fatalf("Update should clear slug input, got %q", seen.Slug)
	}
}
