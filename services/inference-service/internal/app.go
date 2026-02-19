package internal

import (
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/arianthox/brainwaves-next/pkg/events"
	"github.com/arianthox/brainwaves-next/pkg/platform"
)

type App struct {
	cfg platform.Config
	bus *platform.Bus
}

func NewApp(cfg platform.Config) (*App, error) {
	bus, err := platform.NewBus(cfg.NATSURL)
	if err != nil {
		return nil, err
	}
	return &App{cfg: cfg, bus: bus}, nil
}

func (a *App) Close() { a.bus.Close() }

func (a *App) Run() error {
	_, err := a.bus.Subscribe(events.TopicFeatures, "inference-service", a.handleFeatures)
	if err != nil {
		return err
	}
	log.Printf("service=%s subscribed topic=%s", a.cfg.ServiceName, events.TopicFeatures)
	select {}
}

func (a *App) handleFeatures(data []byte) error {
	env, err := events.Decode(data)
	if err != nil {
		return err
	}
	result := env
	result.EventID = uuid.NewString()
	result.OccurredAt = time.Now().UTC()
	result.Payload = map[string]any{
		"event_type":        detectType(env.Payload),
		"confidence":        0.87,
		"detector_version":  "rule-v1",
		"model_version":     "baseline-001",
		"feature_snapshot":  env.Payload,
	}
	result.Meta = mergeMeta(env.Meta, map[string]string{"stage": "inference"})
	out, _ := json.Marshal(result)
	if err := a.bus.Publish(events.TopicEvents, out); err != nil {
		return err
	}
	return a.bus.Publish(events.TopicInference, out)
}

func detectType(payload map[string]any) string {
	if payload == nil {
		return "unknown"
	}
	if v, ok := payload["blink_strength"].(float64); ok && v > 0.6 {
		return "blink_detected"
	}
	return "focus_window"
}

func mergeMeta(a, b map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
