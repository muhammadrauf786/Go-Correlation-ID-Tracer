package tracer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

const HeaderCorrelationID = "X-Correlation-ID"

// contextKey is a custom unexported type to avoid collisions.
type contextKey string

const correlationIDKey contextKey = "correlation_id"

// generateID creates a cryptographically secure 32-character hex string.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Middleware returns a handler that injects or propagates a Correlation ID.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		corrID := r.Header.Get(HeaderCorrelationID)
		
		if corrID == "" {
			corrID = generateID()
		}

		// Inject into context
		ctx := context.WithValue(r.Context(), correlationIDKey, corrID)
		r = r.WithContext(ctx)

		// Inject into response header
		w.Header().Set(HeaderCorrelationID, corrID)

		next.ServeHTTP(w, r)
	})
}

// GetCorrelationID extracts the correlation ID from the request context.
func GetCorrelationID(ctx context.Context) string {
	if id, ok := ctx.Value(correlationIDKey).(string); ok {
		return id
	}
	return ""
}
