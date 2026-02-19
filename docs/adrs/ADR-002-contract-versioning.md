# ADR-002: Contract Versioning

## Decision

All envelope contracts are versioned with `schema_version` and governed via baseline compatibility tests.

## Rationale

- Prevents untracked breaking changes across ingest, processor, inference, and ML workflows.
- Simplifies Flutter and backend compatibility.

## Consequences

- Contract updates require baseline update review.
- CI blocks removals of existing schema fields.
