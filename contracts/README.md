# Contracts

Versioned event contracts for BrainWaves services.

## Versioning policy

- `v1` contracts are backward compatible.
- Fields cannot be removed from existing schemas.
- New fields must be additive.
- `schema_version` starts at `1.0`.

## Topics

- `brainwaves.raw.v1`
- `brainwaves.cleaned.v1`
- `brainwaves.segmented.v1`
- `brainwaves.events.v1`
- `brainwaves.features.v1`
- `brainwaves.inference-result.v1`
- `brainwaves.raw.dlq`

## Compatibility checks

Run:

```bash
go test ./contracts/...
```
