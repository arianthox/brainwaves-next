# signal-processor

## Responsibilities

- Subscribe to raw topic `brainwaves.raw.v1`.
- Apply deterministic cleaning and segmentation.
- Emit:
  - `brainwaves.cleaned.v1`
  - `brainwaves.segmented.v1`
  - `brainwaves.features.v1`

## Runtime model

- Event-driven worker service with queue subscription group `signal-processor`.

## Env vars

- `NATS_URL`
- `POSTGRES_DSN` (reserved for future persistence extensions)
