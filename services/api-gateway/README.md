# api-gateway

## Responsibilities

- External API entrypoint for capture clients.
- Enforce auth policy (deny-by-default via `JWTGuard`).
- Correlation ID propagation.
- Forward validated raw events to `ingest-service`.

## Endpoints

- `GET /healthz`
- `GET /readyz`
- `GET /metrics`
- `POST /v1/events/raw`

## Env vars

- `PORT` (default `8080`)
- `INGEST_URL` (default `http://localhost:8081`)
- `JWT_STATIC_TOKEN` (default `brainwaves-local-token`)
