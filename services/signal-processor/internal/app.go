package internal

import (
	"encoding/json"
	"log"
	"math"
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
	_, err := a.bus.Subscribe(events.TopicRaw, "signal-processor", a.handleRaw)
	if err != nil {
		return err
	}
	log.Printf("service=%s subscribed topic=%s", a.cfg.ServiceName, events.TopicRaw)
	select {}
}

func (a *App) handleRaw(data []byte) error {
	env, err := events.Decode(data)
	if err != nil {
		return err
	}
	cleaned := env
	cleaned.EventID = uuid.NewString()
	cleaned.SchemaVersion = "1.0"
	cleaned.Payload = map[string]any{
		"filtered_signal": env.Payload,
		"quality_score":   qualityScore(env.Payload),
	}
	cleaned.Meta = mergeMeta(env.Meta, map[string]string{"stage": "cleaned"})
	cleaned.OccurredAt = time.Now().UTC()
	cleanedBytes, _ := events.Encode(cleaned)
	if err := a.bus.Publish(events.TopicCleaned, cleanedBytes); err != nil {
		return err
	}

	segmented := cleaned
	segmented.EventID = uuid.NewString()
	segmented.Payload = map[string]any{
		"window_size":  256,
		"window_step":  64,
		"window_index": segmented.SequenceNo / 64,
		"signal":       cleaned.Payload,
	}
	segmented.Meta = mergeMeta(segmented.Meta, map[string]string{"stage": "segmented"})
	segmentedBytes, _ := events.Encode(segmented)
	if err := a.bus.Publish(events.TopicSegmented, segmentedBytes); err != nil {
		return err
	}

	features := segmented
	features.EventID = uuid.NewString()
	features.Payload = map[string]any{
		"bandpower_alpha": normalizedFeature(segmented.SequenceNo, 13.0),
		"bandpower_beta":  normalizedFeature(segmented.SequenceNo, 30.0),
		"blink_strength":  normalizedFeature(segmented.SequenceNo, 120.0),
	}
	features.Meta = mergeMeta(features.Meta, map[string]string{"stage": "features"})
	featuresBytes, _ := json.Marshal(features)
	return a.bus.Publish(events.TopicFeatures, featuresBytes)
}

func qualityScore(payload map[string]any) float64 {
	if payload == nil || len(payload) == 0 {
		return 0.0
	}
	return 0.95
}

func normalizedFeature(seq int64, max float64) float64 {
	v := math.Mod(float64(seq*17+11), max)
	return v / max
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
