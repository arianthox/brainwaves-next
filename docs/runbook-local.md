# Local Runbook

## Start stack

```bash
cd brainwaves-next
make up
```

## Smoke test raw ingest

```bash
curl -X POST http://localhost:8080/v1/events/raw \
  -H "Authorization: Bearer brainwaves-local-token" \
  -H "Content-Type: application/json" \
  -d '{
    "schema_version":"1.0",
    "event_id":"11111111-1111-1111-1111-111111111111",
    "correlation_id":"corr-1",
    "occurred_at":"2026-02-18T15:00:00Z",
    "source":"flutter",
    "device_id":"device-001",
    "session_id":"session-001",
    "sequence_no":1,
    "payload":{"raw_eeg":[10,12,11,14]},
    "meta":{"env":"local"}
  }'
```

## Verify

- `GET http://localhost:8080/healthz`
- `GET http://localhost:8081/readyz`
- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000`

## Stop stack

```bash
make down
```
