# ingest-service

## Responsibilities

- Validate incoming raw envelope payloads.
- Persist raw events to Postgres/Timescale.
- Publish canonical raw events to event bus topic `brainwaves.raw.v1`.
- Publish DLQ payload to `brainwaves.raw.dlq` on publish failure.

## Endpoints

- `GET /healthz`
- `GET /readyz`
- `GET /metrics`
- `POST /internal/events/raw`

## Env vars

- `PORT` (default `8081`)
- `POSTGRES_DSN`
- `NATS_URL`
- `JWT_STATIC_TOKEN`
