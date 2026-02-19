# BrainWaves Next Implementation Blueprint

## Milestones and outcomes

- **P0**: Scaffold repository, contracts, CI.
- **P1**: Flutter capture to gateway to ingest to raw topic.
- **P2**: Processor + inference online path.
- **P3**: Offline ML train/promote flow.
- **P4**: Hardening, performance, and operational runbooks.

## Service ports

- `api-gateway`: `8080`
- `ingest-service`: `8081`
- `signal-processor`: worker
- `inference-service`: worker
- `ml-orchestrator`: `8084`

## Security baseline

- Deny-by-default endpoints using `JWTGuard`.
- Anonymous allowed only for `healthz`, `readyz`, `metrics`.
- Correlation id propagated via `x-correlation-id`.

## Observability baseline

- HTTP request counters/histograms via Prometheus.
- Access logs include service name and correlation id.
- OTel collector enabled in local stack for trace/metric ingestion.

## Rollout controls

- Keep event contracts versioned and backward-compatible.
- Feature-flag detector logic and model version selection through config.
- Promote models via explicit endpoint (`/v1/ml/models/promote`) only.
