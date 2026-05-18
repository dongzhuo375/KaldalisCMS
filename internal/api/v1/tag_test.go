package v1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"KaldalisCMS/internal/api/v1/dto"
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"

	"github.com/gin-gonic/gin"
)

// fakeTagService implements core.TagService for handler-layer tests.
// Each method delegates to an injected function pointer so individual cases
// can wire only the behavior they need.
type fakeTagService struct {
	createFn    func(ctx context.Context, t entity.Tag) (entity.Tag, error)
	getAllFn    func(ctx context.Context) ([]entity.Tag, error)
	getByIDFn   func(ctx context.Context, id uint) (entity.Tag, error)
	getByNameFn func(ctx context.Context, name string) (entity.Tag, error)
	updateFn    func(ctx context.Context, t entity.Tag) (entity.Tag, error)
	deleteFn    func(ctx context.Context, id uint) error
}

func (f *fakeTagService) Create(ctx context.Context, t entity.Tag) (entity.Tag, error) {
	return f.createFn(ctx, t)
}
func (f *fakeTagService) GetAll(ctx context.Context) ([]entity.Tag, error) {
	return f.getAllFn(ctx)
}
func (f *fakeTagService) GetByID(ctx context.Context, id uint) (entity.Tag, error) {
	return f.getByIDFn(ctx, id)
}
func (f *fakeTagService) GetByName(ctx context.Context, name string) (entity.Tag, error) {
	return f.getByNameFn(ctx, name)
}
func (f *fakeTagService) Update(ctx context.Context, t entity.Tag) (entity.Tag, error) {
	return f.updateFn(ctx, t)
}
func (f *fakeTagService) Delete(ctx context.Context, id uint) error {
	return f.deleteFn(ctx, id)
}

func newTagRouter(svc core.TagService) *gin.Engine {
	r := gin.New()
	api := NewTagAPI(svc)
	api.RegisterPublicRoutes(r.Group("/"))
	api.RegisterAdminRoutes(r.Group("/"))
	return r
}

func TestTagAPI_List_Success(t *testing.T) {
	svc := &fakeTagService{
		getAllFn: func(ctx context.Context) ([]entity.Tag, error) {
			return []entity.Tag{{ID: 1, Name: "Go", Slug: "go"}, {ID: 2, Name: "Rust", Slug: "rust"}}, nil
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodGet, "/tags", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d body=%s", w.Code, w.Body.String())
	}
	var got []dto.TagResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Slug != "go" {
		t.Fatalf("body: %+v", got)
	}
}

func TestTagAPI_List_InternalErrorMapping(t *testing.T) {
	svc := &fakeTagService{
		getAllFn: func(ctx context.Context) ([]entity.Tag, error) {
			return nil, fmt.Errorf("db: %w", core.ErrInternalError)
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodGet, "/tags", nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status: %d", w.Code)
	}
	var got dto.ErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.Code != string(core.CodeInternalError) {
		t.Fatalf("code: %s", got.Code)
	}
}

func TestTagAPI_GetByID_Success(t *testing.T) {
	svc := &fakeTagService{
		getByIDFn: func(ctx context.Context, id uint) (entity.Tag, error) {
			if id != 7 {
				t.Fatalf("id not parsed: %d", id)
			}
			return entity.Tag{ID: 7, Name: "Go", Slug: "go"}, nil
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodGet, "/tags/7", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d", w.Code)
	}
	var got dto.TagResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.ID != 7 {
		t.Fatalf("id: %d", got.ID)
	}
}

func TestTagAPI_GetByID_BadID(t *testing.T) {
	// "abc" not parseable, "0" rejected as well.
	for _, p := range []string{"/tags/abc", "/tags/0"} {
		w := doJSON(newTagRouter(&fakeTagService{}), http.MethodGet, p, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("path %s status: %d", p, w.Code)
		}
		var got dto.ErrorResponse
		_ = json.Unmarshal(w.Body.Bytes(), &got)
		if got.Code != string(core.CodeValidationFailed) {
			t.Fatalf("path %s code: %s", p, got.Code)
		}
	}
}

func TestTagAPI_GetByID_NotFoundMapping(t *testing.T) {
	svc := &fakeTagService{
		getByIDFn: func(ctx context.Context, id uint) (entity.Tag, error) {
			return entity.Tag{}, core.ErrNotFound
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodGet, "/tags/99", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestTagAPI_Create_Success(t *testing.T) {
	var captured entity.Tag
	svc := &fakeTagService{
		createFn: func(ctx context.Context, in entity.Tag) (entity.Tag, error) {
			captured = in
			in.ID = 42
			in.Slug = "go" // service-assigned slug
			return in, nil
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodPost, "/tags", dto.CreateTagRequest{Name: "Go"})
	if w.Code != http.StatusCreated {
		t.Fatalf("status: %d body=%s", w.Code, w.Body.String())
	}
	if captured.Name != "Go" {
		t.Fatalf("name not forwarded: %q", captured.Name)
	}
	var got dto.TagResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.ID != 42 || got.Slug != "go" {
		t.Fatalf("body: %+v", got)
	}
}

func TestTagAPI_Create_InvalidBody(t *testing.T) {
	svc := &fakeTagService{} // service must not be called on binding failure
	w := doJSON(newTagRouter(svc), http.MethodPost, "/tags", map[string]any{
		// Name is required → binding rejects
		"slug": "go",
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

func TestTagAPI_Create_DuplicateMapping(t *testing.T) {
	svc := &fakeTagService{
		createFn: func(ctx context.Context, in entity.Tag) (entity.Tag, error) {
			return entity.Tag{}, fmt.Errorf("repo: %w", core.ErrDuplicate)
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodPost, "/tags", dto.CreateTagRequest{Name: "Go"})
	if w.Code != http.StatusConflict {
		t.Fatalf("status: %d", w.Code)
	}
	var got dto.ErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.Code != string(core.CodeDuplicateResource) {
		t.Fatalf("code: %s", got.Code)
	}
}

func TestTagAPI_Update_Success(t *testing.T) {
	var captured entity.Tag
	svc := &fakeTagService{
		updateFn: func(ctx context.Context, in entity.Tag) (entity.Tag, error) {
			captured = in
			return entity.Tag{ID: in.ID, Name: in.Name, Slug: "go"}, nil
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodPut, "/tags/9", dto.UpdateTagRequest{Name: strPtr("Golang")})
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d body=%s", w.Code, w.Body.String())
	}
	if captured.ID != 9 || captured.Name != "Golang" {
		t.Fatalf("entity not assembled: %+v", captured)
	}
	// Slug 不应该从请求传过来，service 返回的 slug 才是权威
	if captured.Slug != "" {
		t.Fatalf("slug should not be forwarded from request: %q", captured.Slug)
	}
}

func TestTagAPI_Update_BadID(t *testing.T) {
	w := doJSON(newTagRouter(&fakeTagService{}), http.MethodPut, "/tags/0", dto.UpdateTagRequest{Name: strPtr("x")})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestTagAPI_Update_NotFoundMapping(t *testing.T) {
	svc := &fakeTagService{
		updateFn: func(ctx context.Context, in entity.Tag) (entity.Tag, error) {
			return entity.Tag{}, core.ErrNotFound
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodPut, "/tags/9", dto.UpdateTagRequest{Name: strPtr("x")})
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d", w.Code)
	}
}

func TestTagAPI_Delete_Success(t *testing.T) {
	svc := &fakeTagService{
		deleteFn: func(ctx context.Context, id uint) error {
			if id != 5 {
				t.Fatalf("id not parsed: %d", id)
			}
			return nil
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodDelete, "/tags/5", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status: %d", w.Code)
	}
	var got dto.MessageResponse
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if !strings.Contains(got.Message, "deleted") {
		t.Fatalf("message: %q", got.Message)
	}
}

func TestTagAPI_Delete_NotFoundMapping(t *testing.T) {
	svc := &fakeTagService{
		deleteFn: func(ctx context.Context, id uint) error {
			return core.ErrNotFound
		},
	}
	w := doJSON(newTagRouter(svc), http.MethodDelete, "/tags/5", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: %d", w.Code)
	}
	// Sanity: wrap还是裸露都得能被 errors.Is 识别
	if !errors.Is(fmt.Errorf("svc: %w", core.ErrNotFound), core.ErrNotFound) {
		t.Fatal("errors.Is broke — test premise invalid")
	}
}
