create extension if not exists timescaledb;

create table if not exists raw_events (
    event_id text primary key,
    correlation_id text not null,
    occurred_at timestamptz not null,
    source text not null,
    device_id text not null,
    session_id text not null,
    sequence_no bigint not null,
    payload jsonb not null,
    meta jsonb not null default '{}'::jsonb
);

create table if not exists processed_events (
    event_id text primary key,
    correlation_id text not null,
    stage text not null,
    occurred_at timestamptz not null,
    device_id text not null,
    session_id text not null,
    sequence_no bigint not null,
    payload jsonb not null,
    meta jsonb not null default '{}'::jsonb
);

create table if not exists model_registry (
    model_version text primary key,
    stage text not null,
    metrics jsonb not null,
    created_at timestamptz not null default now()
);

create index if not exists idx_raw_events_device_time on raw_events(device_id, occurred_at desc);
create index if not exists idx_processed_events_stage_time on processed_events(stage, occurred_at desc);
