package internal

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/arianthox/brainwaves-next/pkg/platform"
)

type App struct {
	cfg platform.Config
}

type trainRequest struct {
	DatasetRef string `json:"dataset_ref"`
	Algorithm  string `json:"algorithm"`
}

func NewApp(cfg platform.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.Handle("/metrics", platform.MetricsHandler())
	mux.HandleFunc("/v1/ml/train", a.handleTrain)
	mux.HandleFunc("/v1/ml/models/promote", a.handlePromote)
}

func (a *App) handleTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req trainRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	jobID := uuid.NewString()
	artifactPath := filepath.Join(a.cfg.ObjectStorePath, "models", jobID+".json")
	_ = os.MkdirAll(filepath.Dir(artifactPath), 0o755)
	artifact := map[string]any{
		"job_id":        jobID,
		"dataset_ref":   req.DatasetRef,
		"algorithm":     req.Algorithm,
		"model_version": "model-" + time.Now().UTC().Format("20060102150405"),
		"metrics": map[string]float64{
			"precision": 0.81,
			"recall":    0.79,
			"f1":        0.80,
		},
	}
	b, _ := json.MarshalIndent(artifact, "", "  ")
	_ = os.WriteFile(artifactPath, b, 0o644)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"job_id": jobID, "artifact_path": artifactPath, "status": "completed"})
}

func (a *App) handlePromote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type promoteReq struct {
		ModelVersion string `json:"model_version"`
		Stage        string `json:"stage"`
	}
	var req promoteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"model_version": req.ModelVersion,
		"stage":         req.Stage,
		"registry_url":  a.cfg.ModelRegistry,
		"status":        "promoted",
	})
}
