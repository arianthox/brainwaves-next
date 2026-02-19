# BrainWaves Next (Greenfield)

Greenfield BrainWaves platform implemented with Go services and a Flutter capture client.

## Goals

- Capture NeuroSky brainwaves from a Flutter app (Android bridge).
- Persist raw and processed signals.
- Extract features and detect patterns/events.
- Provide a production-ready path for ML training and inference.

## Structure

- `services/`
  - `api-gateway`
  - `ingest-service`
  - `signal-processor`
  - `inference-service`
  - `ml-orchestrator`
- `apps/brainwaves-capture-flutter`
- `contracts/`
- `infra/`
- `pkg/`
- `docs/adrs/`

## Quick start

```bash
cd brainwaves-next
make deps
make test
make up
```

## Event bus choice

The platform is bus-agnostic through a publisher/subscriber abstraction. NATS is used for local runtime.
