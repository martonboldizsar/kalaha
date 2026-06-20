package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres is a Store backed by a Postgres database (e.g. Supabase). The schema
// is created on demand by Migrate.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres connects to the database at url and ensures the schema exists.
func NewPostgres(ctx context.Context, url string) (*Postgres, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	p := &Postgres{pool: pool}
	if err := p.Migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return p, nil
}

// Close releases the connection pool.
func (p *Postgres) Close() { p.pool.Close() }

// Migrate creates the tables used by the application if they do not exist.
func (p *Postgres) Migrate(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS agents (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    hyperparams     JSONB NOT NULL,
    network         JSONB NOT NULL,
    win_rate_random DOUBLE PRECISION NOT NULL DEFAULT 0,
    win_rate_minimax DOUBLE PRECISION NOT NULL DEFAULT 0,
    episodes        INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS training_runs (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    status       TEXT NOT NULL,
    hyperparams  JSONB NOT NULL,
    metrics      JSONB NOT NULL DEFAULT '[]'::jsonb,
    error        TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);`
	_, err := p.pool.Exec(ctx, schema)
	return err
}

func (p *Postgres) SaveAgent(ctx context.Context, a *Agent) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
	_, err := p.pool.Exec(ctx, `
INSERT INTO agents (id, name, hyperparams, network, win_rate_random, win_rate_minimax, episodes, created_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (id) DO UPDATE SET
    name=EXCLUDED.name, hyperparams=EXCLUDED.hyperparams, network=EXCLUDED.network,
    win_rate_random=EXCLUDED.win_rate_random, win_rate_minimax=EXCLUDED.win_rate_minimax,
    episodes=EXCLUDED.episodes`,
		a.ID, a.Name, a.Hyperparams, a.Network, a.WinRateRandom, a.WinRateMinimax, a.Episodes, a.CreatedAt)
	return err
}

func (p *Postgres) ListAgents(ctx context.Context) ([]*Agent, error) {
	rows, err := p.pool.Query(ctx, `
SELECT id, name, hyperparams, network, win_rate_random, win_rate_minimax, episodes, created_at
FROM agents ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Agent
	for rows.Next() {
		var a Agent
		if err := rows.Scan(&a.ID, &a.Name, &a.Hyperparams, &a.Network,
			&a.WinRateRandom, &a.WinRateMinimax, &a.Episodes, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}

func (p *Postgres) GetAgent(ctx context.Context, id string) (*Agent, error) {
	var a Agent
	err := p.pool.QueryRow(ctx, `
SELECT id, name, hyperparams, network, win_rate_random, win_rate_minimax, episodes, created_at
FROM agents WHERE id=$1`, id).Scan(&a.ID, &a.Name, &a.Hyperparams, &a.Network,
		&a.WinRateRandom, &a.WinRateMinimax, &a.Episodes, &a.CreatedAt)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return &a, nil
}

func (p *Postgres) DeleteAgent(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM agents WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) SaveRun(ctx context.Context, r *Run) error {
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now()
	}
	r.UpdatedAt = time.Now()
	_, err := p.pool.Exec(ctx, `
INSERT INTO training_runs (id, name, status, hyperparams, metrics, error, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (id) DO UPDATE SET
    name=EXCLUDED.name, status=EXCLUDED.status, hyperparams=EXCLUDED.hyperparams,
    metrics=EXCLUDED.metrics, error=EXCLUDED.error, updated_at=EXCLUDED.updated_at`,
		r.ID, r.Name, r.Status, r.Hyperparams, r.Metrics, r.Error, r.CreatedAt, r.UpdatedAt)
	return err
}

func (p *Postgres) ListRuns(ctx context.Context) ([]*Run, error) {
	rows, err := p.pool.Query(ctx, `
SELECT id, name, status, hyperparams, metrics, error, created_at, updated_at
FROM training_runs ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Run
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.ID, &r.Name, &r.Status, &r.Hyperparams, &r.Metrics,
			&r.Error, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

func (p *Postgres) GetRun(ctx context.Context, id string) (*Run, error) {
	var r Run
	err := p.pool.QueryRow(ctx, `
SELECT id, name, status, hyperparams, metrics, error, created_at, updated_at
FROM training_runs WHERE id=$1`, id).Scan(&r.ID, &r.Name, &r.Status, &r.Hyperparams,
		&r.Metrics, &r.Error, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return &r, nil
}
