-- Migration 0001: initial jobs table.
-- Design note: fields we FILTER or SORT on (state, created_at, last_heartbeat)
-- are first-class columns so they can be indexed. The spec is stored as JSONB
-- because we only ever read it back whole and it will grow over time
-- (priority, GPU requests) without needing a schema change.

CREATE TABLE IF NOT EXISTS jobs (
    id             TEXT        PRIMARY KEY,
    spec           JSONB       NOT NULL,
    state          TEXT        NOT NULL,
    attempts       INT         NOT NULL DEFAULT 0,
    worker_id      TEXT,
    last_heartbeat TIMESTAMPTZ,
    message        TEXT,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);

-- Speeds up the worker's constant question: "which jobs are QUEUED?"
CREATE INDEX IF NOT EXISTS idx_jobs_state ON jobs (state);
