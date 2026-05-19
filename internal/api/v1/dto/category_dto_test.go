package dto

import (
	"testing"

	"KaldalisCMS/internal/core/entity"
)

func TestCreateCategoryRequest_ToEntity(t *testing.T) {
	r := &CreateCategoryRequest{Name: "tech", Slug: "tech-news"}
	got := r.ToEntity()
	if got.Name != "tech" {
		t.Fatalf("name: %q", got.Name)
	}
	if got.Slug != "tech-news" {
		t.Fatalf("slug: %q", got.Slug)
	}
}

func TestUpdateCategoryRequest_ToEntity(t *testing.T) {
	name := "new"
	r := &UpdateCategoryRequest{Name: &name}
	got := r.ToEntity()
	if got.Name != "new" {
		t.Fatalf("name: %q", got.Name)
	}

	r2 := &UpdateCategoryRequest{}
	got2 := r2.ToEntity()
	if got2.Name != "" {
		t.Fatalf("nil name should leave empty: %q", got2.Name)
	}
}

func TestToCategoryResponse(t *testing.T) {
	got := ToCategoryResponse(entity.Category{ID: 1, Name: "tech", Slug: "tech"})
	if got.ID != 1 || got.Name != "tech" || got.Slug != "tech" {
		t.Fatalf("unexpected: %+v", got)
	}
}

func TestToCategoryListResponse_Empty(t *testing.T) {
	got := ToCategoryListResponse(nil)
	if got == nil {
		t.Fatal("want empty slice not nil (JSON contract)")
	}
	if len(got) != 0 {
		t.Fatalf("len: %d", len(got))
	}
}

func TestToCategoryListResponse_Many(t *testing.T) {
	got := ToCategoryListResponse([]entity.Category{{ID: 1}, {ID: 2}})
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 2 {
		t.Fatalf("unexpected: %+v", got)
	}
}
