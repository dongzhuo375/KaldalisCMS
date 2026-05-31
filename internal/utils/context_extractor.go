package utils

import "context"

const (
	RequestIDHeader = "X-Request-Id"
	UserAgentHeader = "User-Agent"
)

type contextKey string

const (
	ctxKeyRequestID contextKey = "kaldalis_request_id"
	ctxKeyUserID    contextKey = "kaldalis_user_id"
	ctxKeyClientIP  contextKey = "kaldalis_client_ip"
)

// WithRequestID injects request ID into context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, ctxKeyRequestID, requestID)
}

// RequestIDFromContext extracts request ID from context.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	val, ok := ctx.Value(ctxKeyRequestID).(string)
	return val, ok
}

// WithUserID injects user ID into context.
func WithUserID(ctx context.Context, userID uint) context.Context {
	return context.WithValue(ctx, ctxKeyUserID, userID)
}

// UserIDFromContext extracts user ID from context.
func UserIDFromContext(ctx context.Context) (uint, bool) {
	val, ok := ctx.Value(ctxKeyUserID).(uint)
	return val, ok
}

// WithClientIP injects client IP into context.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ctxKeyClientIP, ip)
}

// ClientIPFromContext extracts client IP from context.
func ClientIPFromContext(ctx context.Context) (string, bool) {
	val, ok := ctx.Value(ctxKeyClientIP).(string)
	return val, ok
}
