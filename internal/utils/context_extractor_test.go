package utils

import (
	"context"
	"testing"
)

func TestContextExtractor(t *testing.T) {
	ctx := context.Background()

	// Test RequestID
	t.Run("RequestID", func(t *testing.T) {
		reqID := "req-123"
		ctxWithReq := WithRequestID(ctx, reqID)

		val, ok := RequestIDFromContext(ctxWithReq)
		if !ok || val != reqID {
			t.Errorf("Expected RequestID %s, got %s (ok: %v)", reqID, val, ok)
		}

		// Non-existent
		_, ok = RequestIDFromContext(ctx)
		if ok {
			t.Error("Expected RequestID to be absent in empty context")
		}
	})

	// Test UserID
	t.Run("UserID", func(t *testing.T) {
		userID := uint(42)
		ctxWithUser := WithUserID(ctx, userID)

		val, ok := UserIDFromContext(ctxWithUser)
		if !ok || val != userID {
			t.Errorf("Expected UserID %d, got %d (ok: %v)", userID, val, ok)
		}
	})

	// Test ClientIP
	t.Run("ClientIP", func(t *testing.T) {
		ip := "192.168.1.1"
		ctxWithIP := WithClientIP(ctx, ip)

		val, ok := ClientIPFromContext(ctxWithIP)
		if !ok || val != ip {
			t.Errorf("Expected ClientIP %s, got %s (ok: %v)", ip, val, ok)
		}
	})
}
