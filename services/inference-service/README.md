# inference-service

## Responsibilities

- Subscribe to `brainwaves.features.v1`.
- Run baseline rule/model inference.
- Emit:
  - `brainwaves.events.v1`
  - `brainwaves.inference-result.v1`

## Detector outputs

- `event_type`
- `confidence`
- `detector_version`
- `model_version`

## Env vars

- `NATS_URL`
- `POSTGRES_DSN` (reserved for write-path extension)
