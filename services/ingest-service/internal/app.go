package internal

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/arianthox/brainwaves-next/pkg/events"
	"github.com/arianthox/brainwaves-next/pkg/platform"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type App struct {
	cfg platform.Config
	db  *sql.DB
	bus *platform.Bus
}

func NewApp(cfg platform.Config) (*App, error) {
	db, err := sql.Open("pgx", cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetMaxOpenConns(10)

	bus, err := platform.NewBus(cfg.NATSURL)
	if err != nil {
		return nil, err
	}

	return &App{cfg: cfg, db: db, bus: bus}, nil
}

func (a *App) Close() {
	if a.db != nil {
		_ = a.db.Close()
	}
	if a.bus != nil {
		a.bus.Close()
	}
}

func (a *App) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", a.handleReady)
	mux.Handle("/metrics", platform.MetricsHandler())
	mux.HandleFunc("/internal/events/raw", a.handleRawIngest)
}

func (a *App) handleReady(w http.ResponseWriter, _ *http.Request) {
	if err := a.db.Ping(); err != nil {
		http.Error(w, "db unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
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
	if err := a.persistRaw(env); err != nil {
		http.Error(w, "failed to persist", http.StatusInternalServerError)
		return
	}
	data, _ := events.Encode(env)
	if err := a.bus.Publish(events.TopicRaw, data); err != nil {
		_ = a.publishDLQ(env, "BUS_PUBLISH_FAILED", err.Error())
		http.Error(w, "failed to publish", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (a *App) persistRaw(env events.Envelope) error {
	if a.db == nil {
		return errors.New("db nil")
	}
	payload, _ := json.Marshal(env.Payload)
	meta, _ := json.Marshal(env.Meta)
	_, err := a.db.Exec(`
		insert into raw_events
		(event_id, correlation_id, occurred_at, source, device_id, session_id, sequence_no, payload, meta)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		on conflict (event_id) do nothing
	`, env.EventID, env.CorrelationID, env.OccurredAt, env.Source, env.DeviceID, env.SessionID, env.SequenceNo, payload, meta)
	return err
}

func (a *App) publishDLQ(env events.Envelope, code, message string) error {
	dlq := map[string]any{
		"schema_version": env.SchemaVersion,
		"event_id":       env.EventID,
		"correlation_id": env.CorrelationID,
		"occurred_at":    time.Now().UTC(),
		"source":         env.Source,
		"device_id":      env.DeviceID,
		"session_id":     env.SessionID,
		"sequence_no":    env.SequenceNo,
		"payload": map[string]any{
			"error_code":    code,
			"error_message": message,
			"original":      env,
		},
		"meta": map[string]string{"dlq": "true"},
	}
	b, _ := json.Marshal(dlq)
	return a.bus.Publish(events.TopicRawDLQ, b)
}
