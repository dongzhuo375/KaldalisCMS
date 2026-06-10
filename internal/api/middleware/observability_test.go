package middleware

import (
	"KaldalisCMS/internal/api/errorx"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestContext())

	router.GET("/test", func(c *gin.Context) {
		reqID, _ := c.Get(errorx.CtxRequestIDKey)
		c.String(200, reqID.(string))
	})

	t.Run("GeneratesNewReqID", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)

		if w.Code != 200 {
			t.Errorf("Expected 200, got %d", w.Code)
		}

		resID := w.Body.String()
		headerID := w.Header().Get(errorx.HeaderRequestID)

		if resID == "" || headerID == "" {
			t.Error("Expected request ID to be generated")
		}

		if resID != headerID {
			t.Errorf("Expected context ID %s and header ID %s to match", resID, headerID)
		}
	})

	t.Run("UsesExistingReqID", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set(errorx.HeaderRequestID, "existing-id")
		router.ServeHTTP(w, req)

		resID := w.Body.String()
		headerID := w.Header().Get(errorx.HeaderRequestID)

		if resID != "existing-id" {
			t.Errorf("Expected body to be existing-id, got %s", resID)
		}

		if headerID != "existing-id" {
			t.Errorf("Expected header to be existing-id, got %s", headerID)
		}
	})
}

func TestRecoverAsContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RecoverAsContract())

	router.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/panic", nil)

	// This should not panic unrecovered
	router.ServeHTTP(w, req)

	if w.Code != 500 {
		t.Errorf("Expected 500, got %d", w.Code)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("Expected structured error response")
	}
}

func TestObserveHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestContext(), ObserveHTTP())

	router.GET("/metrics-test", func(c *gin.Context) {
		c.Set(errorx.CtxErrorCodeKey, "MOCK_ERROR")
		c.Status(400)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/metrics-test", nil)

	// Metrics will be incremented. We just test that the middleware doesn't crash here.
	router.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}
