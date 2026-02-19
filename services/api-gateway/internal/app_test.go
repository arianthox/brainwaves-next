package internal

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arianthox/brainwaves-next/pkg/platform"
)

func TestRawIngestRejectsInvalidPayload(t *testing.T) {
	app := NewApp(platform.Load("api-gateway", "8080"))
	mux := http.NewServeMux()
	app.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/events/raw", bytes.NewBufferString(`{"bad":true}`))
	req.Header.Set("Authorization", "Bearer brainwaves-local-token")
	rr := httptest.NewRecorder()

	handler := platform.JWTGuard("brainwaves-local-token", mux)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}
