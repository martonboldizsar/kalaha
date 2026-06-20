// Package store defines persistence models for trained agents and training runs
// and provides both an in-memory implementation and a Postgres (Supabase) one.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

// Agent is a persisted, trained policy network with summary metrics.
type Agent struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Hyperparams    json.RawMessage `json:"hyperparams"`
	Network        json.RawMessage `json:"network"`
	WinRateRandom  float64         `json:"winRateRandom"`
	WinRateMinimax float64         `json:"winRateMinimax"`
	Episodes       int             `json:"episodes"`
	CreatedAt      time.Time       `json:"createdAt"`
}

// Run is a record of a training session and its collected metric history.
type Run struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Status      string          `json:"status"` // running | done | error | cancelled
	Hyperparams json.RawMessage `json:"hyperparams"`
	Metrics     json.RawMessage `json:"metrics"`
	Error       string          `json:"error,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

// Store is the persistence interface used by the API layer.
type Store interface {
	SaveAgent(ctx context.Context, a *Agent) error
	ListAgents(ctx context.Context) ([]*Agent, error)
	GetAgent(ctx context.Context, id string) (*Agent, error)
	DeleteAgent(ctx context.Context, id string) error

	SaveRun(ctx context.Context, r *Run) error
	ListRuns(ctx context.Context) ([]*Run, error)
	GetRun(ctx context.Context, id string) (*Run, error)

	Close()
}
