package internal

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arianthox/brainwaves-next/pkg/platform"
)

func TestTrainEndpointReturnsOK(t *testing.T) {
	app := NewApp(platform.Load("ml-orchestrator", "8084"))
	mux := http.NewServeMux()
	app.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/ml/train", bytes.NewBufferString(`{"dataset_ref":"s3://bucket/ds","algorithm":"xgboost"}`))
	req.Header.Set("Authorization", "Bearer brainwaves-local-token")
	rr := httptest.NewRecorder()

	handler := platform.JWTGuard("brainwaves-local-token", mux)
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}
