package internal

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/arianthox/brainwaves-next/pkg/events"
	"github.com/arianthox/brainwaves-next/pkg/platform"
)

type App struct {
	cfg        platform.Config
	httpClient *http.Client
}

func NewApp(cfg platform.Config) *App {
	return &App{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (a *App) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.Handle("/metrics", platform.MetricsHandler())
	mux.HandleFunc("/v1/events/raw", a.handleRawIngest)
}

func (a *App) handleRawIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var env events.Envelope
	if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if err := env.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	buf, _ := json.Marshal(env)
	req, _ := http.NewRequest(http.MethodPost, a.cfg.IngestURL+"/internal/events/raw", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-correlation-id", r.Header.Get("x-correlation-id"))
	req.Header.Set("Authorization", r.Header.Get("Authorization"))

	resp, err := a.httpClient.Do(req)
	if err != nil {
		http.Error(w, "ingest unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		http.Error(w, string(b), resp.StatusCode)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
