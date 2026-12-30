-- +goose Up
CREATE TABLE runs(
    id TEXT PRIMARY KEY,
    seq BIGINT GENERATED ALWAYS AS IDENTITY UNIQUE,
    request_key TEXT NOT NULL UNIQUE,
    spec JSONB NOT NULL,
    experiment TEXT NOT NULL,
    title TEXT NOT NULL,
    platform TEXT NOT NULL,
    research_id TEXT NOT NULL DEFAULT '',
    resource TEXT NOT NULL CHECK (resource IN ('cpu', 'gpu')),
    timing BOOLEAN NOT NULL DEFAULT FALSE,
    state TEXT NOT NULL CHECK (state IN ('queued', 'submitting', 'remote_queued', 'unconfirmed', 'running', 'succeeded', 'failed', 'cancelled', 'unknown')),
    result_state TEXT NOT NULL CHECK (result_state IN ('pending', 'collecting', 'ready', 'unavailable', 'failed')),
    events JSONB NOT NULL DEFAULT '[]',
    logs JSONB NOT NULL DEFAULT '[]',
    row_version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX runs_queued_idx ON runs(seq) WHERE state = 'queued';
-- +goose Down
DROP TABLE runs;