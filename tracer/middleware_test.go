package tracer

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTracerMiddleware(t *testing.T) {
	// Handler that tests if context was injected correctly
	var capturedID string
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = GetCorrelationID(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	handler := Middleware(nextHandler)

	// Test 1: No ID provided (Generation)
	req1, _ := http.NewRequest("GET", "/", nil)
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)

	if rr1.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %v", rr1.Code)
	}
	
	respID := rr1.Header().Get(HeaderCorrelationID)
	if respID == "" {
		t.Errorf("Expected generated correlation ID in response header")
	}
	if len(respID) != 32 {
		t.Errorf("Expected 32-char hex string, got length %d", len(respID))
	}
	if capturedID != respID {
		t.Errorf("Context ID (%s) does not match Response ID (%s)", capturedID, respID)
	}

	// Test 2: ID provided (Propagation)
	req2, _ := http.NewRequest("GET", "/", nil)
	presetID := "custom-trace-id-12345"
	req2.Header.Set(HeaderCorrelationID, presetID)
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)

	if rr2.Header().Get(HeaderCorrelationID) != presetID {
		t.Errorf("Expected propagated correlation ID %s", presetID)
	}
	if capturedID != presetID {
		t.Errorf("Context ID (%s) does not match preset ID (%s)", capturedID, presetID)
	}
}
