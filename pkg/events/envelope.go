package events

import (
	"encoding/json"
	"errors"
	"time"
)

const (
	TopicRaw       = "brainwaves.raw.v1"
	TopicCleaned   = "brainwaves.cleaned.v1"
	TopicSegmented = "brainwaves.segmented.v1"
	TopicEvents    = "brainwaves.events.v1"
	TopicFeatures  = "brainwaves.features.v1"
	TopicInference = "brainwaves.inference-result.v1"
	TopicRawDLQ    = "brainwaves.raw.dlq"
)

type Envelope struct {
	SchemaVersion string                 `json:"schema_version"`
	EventID       string                 `json:"event_id"`
	CorrelationID string                 `json:"correlation_id"`
	OccurredAt    time.Time              `json:"occurred_at"`
	Source        string                 `json:"source"`
	DeviceID      string                 `json:"device_id"`
	SessionID     string                 `json:"session_id"`
	SequenceNo    int64                  `json:"sequence_no"`
	Payload       map[string]any         `json:"payload"`
	Meta          map[string]string      `json:"meta"`
}

func (e Envelope) Validate() error {
	if e.SchemaVersion == "" || e.EventID == "" || e.CorrelationID == "" {
		return errors.New("missing envelope identifiers")
	}
	if e.DeviceID == "" || e.Source == "" {
		return errors.New("missing source/device")
	}
	if e.Payload == nil {
		return errors.New("missing payload")
	}
	return nil
}

func Encode(e Envelope) ([]byte, error) {
	return json.Marshal(e)
}

func Decode(data []byte) (Envelope, error) {
	var e Envelope
	err := json.Unmarshal(data, &e)
	return e, err
}
