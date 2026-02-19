# ADR-001: Event Bus

## Decision

Use NATS as the default local and early-stage event bus, with abstraction to allow Kafka migration later.

## Rationale

- Lower operational overhead for greenfield bootstrap.
- Sufficient throughput for initial EEG event volumes.
- Preserves option to migrate to Kafka when replay and large-scale fan-out are required.

## Consequences

- Event publishing/subscription is wrapped behind `pkg/platform/bus.go`.
- Topics are stable and versioned independent of transport.
