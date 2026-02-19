# ml-orchestrator

## Responsibilities

- Trigger and track offline training jobs.
- Persist training artifacts to object-store path.
- Expose model promotion endpoint with registry target metadata.

## Endpoints

- `GET /healthz`
- `GET /readyz`
- `GET /metrics`
- `POST /v1/ml/train`
- `POST /v1/ml/models/promote`

## Env vars

- `PORT` (default `8084`)
- `OBJECT_STORE_PATH` (default `./data/object-store`)
- `MODEL_REGISTRY_URL`
- `JWT_STATIC_TOKEN`
