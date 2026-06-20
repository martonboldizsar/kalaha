-- Kalaha schema for Supabase / Postgres.
-- The backend also applies this automatically on startup (see internal/store/postgres.go),
-- but this file is the source of truth for managed migrations.

CREATE TABLE IF NOT EXISTS agents (
    id               TEXT PRIMARY KEY,
    name             TEXT NOT NULL,
    hyperparams      JSONB NOT NULL,
    network          JSONB NOT NULL,
    win_rate_random  DOUBLE PRECISION NOT NULL DEFAULT 0,
    win_rate_minimax DOUBLE PRECISION NOT NULL DEFAULT 0,
    episodes         INTEGER NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS agents_created_at_idx ON agents (created_at DESC);

CREATE TABLE IF NOT EXISTS training_runs (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    status      TEXT NOT NULL,
    hyperparams JSONB NOT NULL,
    metrics     JSONB NOT NULL DEFAULT '[]'::jsonb,
    error       TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS training_runs_created_at_idx ON training_runs (created_at DESC);
