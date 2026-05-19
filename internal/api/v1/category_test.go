package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"KaldalisCMS/internal/api/v1/dto"
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"

	"github.com/gin-gonic/gin"
)

// fakeCategoryService mirrors fakeTagService — minimal core.CategoryService stub.
type fakeCategoryService struct {
	createFn    func(ctx context.Context, c entity.Category) (entity.Category, error)
	getAllFn    func(ctx context.Context) ([]entity.Category, error)
	getByIDFn   func(ctx context.Context, id uint) (entity.Category, error)
	getByNameFn func(ctx context.Context, name string) (entity.Category, error)
	updateFn    func(ctx context.Context, c entity.Category) (entity.Category, error)
	deleteFn    func(ctx context.Context, id uint) error
}

func (f *fakeCategoryService) Create(ctx context.Context, c entity.Category) (entity.Category, error) {
	return f.createFn(ctx, c)
}
func (f *fakeCategoryService) GetAll(ctx context.Context) ([]entity.Category, error) {
	return f.getAllFn(ctx)
}
func (f *fakeCategoryService) GetByID(ctx context.Context, id uint) (entity.Category, error) {
	return f.getByIDFn(ctx, id)
}
func (f *fakeCategoryService) GetByName(ctx context.Context, name string) (entity.Category, error) {
	return f.getByNameFn(ctx, name)
}
func (f *fakeCategoryService) Update(ctx context.Context, c entity.Category) (entity.Category, error) {
	return f.updateFn(ctx, c)
}
func (f *fakeCategoryService) Delete(ctx context.Context, id uint) error {
	return f.deleteFn(ctx, id)
}

func newCategoryRouter(svc core.CategoryService) *gin.Engine {
	r := gin.New()
	api := NewCategoryAPI(svc)
	api.RegisterPublicRoutes(r.Group("/"))
	api.RegisterAdminRoutes(r.Group("/"))
	return r
}

func TestCategoryAPI_List_Success(t *testing.T) {
	svc := &fakeCategoryService{
		getAllFn: func(ctx context.Context) ([]entity.Category, error) {
			return []entity.Category{
				{ID: 1, Name: "Tech", Slug: "tech"},
				{ID: 2, Name: "Life", Slug: "life"},
			}, nil
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodGet, "/categories", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d body=%s", w.Code, w.Body.String())
	}
	var got []dto.CategoryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Slug != "life" {
		t.Fatalf("body: %+v", got)
	}
}

func TestCategoryAPI_List_InternalErrorMapping(t *testing.T) {
	svc := &fakeCategoryService{
		getAllFn: func(ctx context.Context) ([]entity.Category, error) {
			return nil, fmt.Errorf("db: %w", core.ErrInternalError)
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodGet, "/categories", nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestCategoryAPI_GetByID_Success(t *testing.T) {
	svc := &fakeCategoryService{
		getByIDFn: func(ctx context.Context, id uint) (entity.Category, error) {
			if id != 3 {
				t.Fatalf("id not parsed: %d", id)
			}
			return entity.Category{ID: 3, Name: "Tech", Slug: "tech"}, nil
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodGet, "/categories/3", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d", w.Code)
	}
	var got dto.CategoryResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.ID != 3 || got.Slug != "tech" {
		t.Fatalf("body: %+v", got)
	}
}

func TestCategoryAPI_GetByID_BadID(t *testing.T) {
	for _, p := range []string{"/categories/abc", "/categories/0"} {
		w := doJSON(newCategoryRouter(&fakeCategoryService{}), http.MethodGet, p, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("path %s status: %d", p, w.Code)
		}
	}
}

func TestCategoryAPI_GetByID_NotFoundMapping(t *testing.T) {
	svc := &fakeCategoryService{
		getByIDFn: func(ctx context.Context, id uint) (entity.Category, error) {
			return entity.Category{}, core.ErrNotFound
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodGet, "/categories/99", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestCategoryAPI_Create_Success(t *testing.T) {
	var captured entity.Category
	svc := &fakeCategoryService{
		createFn: func(ctx context.Context, in entity.Category) (entity.Category, error) {
			captured = in
			in.ID = 11
			in.Slug = "tech"
			return in, nil
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodPost, "/categories", dto.CreateCategoryRequest{Name: "Tech"})
	if w.Code != http.StatusCreated {
		t.Fatalf("status: %d body=%s", w.Code, w.Body.String())
	}
	if captured.Name != "Tech" {
		t.Fatalf("name not forwarded: %q", captured.Name)
	}
	var got dto.CategoryResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.ID != 11 || got.Slug != "tech" {
		t.Fatalf("body: %+v", got)
	}
}

func TestCategoryAPI_Create_InvalidBody(t *testing.T) {
	svc := &fakeCategoryService{}
	w := doJSON(newCategoryRouter(svc), http.MethodPost, "/categories", map[string]any{
		"slug": "tech", // Name 缺失，binding 应该拒绝
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
	var got dto.ErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.Code != string(core.CodeValidationFailed) {
		t.Fatalf("code: %s", got.Code)
	}
}

func TestCategoryAPI_Create_DuplicateMapping(t *testing.T) {
	svc := &fakeCategoryService{
		createFn: func(ctx context.Context, in entity.Category) (entity.Category, error) {
			return entity.Category{}, fmt.Errorf("repo: %w", core.ErrDuplicate)
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodPost, "/categories", dto.CreateCategoryRequest{Name: "Tech"})
	if w.Code != http.StatusConflict {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestCategoryAPI_Update_Success(t *testing.T) {
	var captured entity.Category
	svc := &fakeCategoryService{
		updateFn: func(ctx context.Context, in entity.Category) (entity.Category, error) {
			captured = in
			return entity.Category{ID: in.ID, Name: in.Name, Slug: "tech"}, nil
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodPut, "/categories/4", dto.UpdateCategoryRequest{Name: strPtr("Technology")})
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d body=%s", w.Code, w.Body.String())
	}
	if captured.ID != 4 || captured.Name != "Technology" {
		t.Fatalf("entity not assembled: %+v", captured)
	}
	if captured.Slug != "" {
		t.Fatalf("slug should not be forwarded from request: %q", captured.Slug)
	}
}

func TestCategoryAPI_Update_BadID(t *testing.T) {
	w := doJSON(newCategoryRouter(&fakeCategoryService{}), http.MethodPut, "/categories/0", dto.UpdateCategoryRequest{Name: strPtr("x")})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestCategoryAPI_Update_NotFoundMapping(t *testing.T) {
	svc := &fakeCategoryService{
		updateFn: func(ctx context.Context, in entity.Category) (entity.Category, error) {
			return entity.Category{}, core.ErrNotFound
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodPut, "/categories/4", dto.UpdateCategoryRequest{Name: strPtr("x")})
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestCategoryAPI_Delete_Success(t *testing.T) {
	svc := &fakeCategoryService{
		deleteFn: func(ctx context.Context, id uint) error {
			if id != 6 {
				t.Fatalf("id not parsed: %d", id)
			}
			return nil
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodDelete, "/categories/6", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d", w.Code)
	}
	var got dto.MessageResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if !strings.Contains(got.Message, "deleted") {
		t.Fatalf("message: %q", got.Message)
	}
}

func TestCategoryAPI_Delete_NotFoundMapping(t *testing.T) {
	svc := &fakeCategoryService{
		deleteFn: func(ctx context.Context, id uint) error {
			return core.ErrNotFound
		},
	}
	w := doJSON(newCategoryRouter(svc), http.MethodDelete, "/categories/6", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d", w.Code)
	}
}
