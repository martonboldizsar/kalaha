// Package trainmgr manages asynchronous training runs and live metric streaming
// to connected dashboard clients.
package trainmgr

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kalaha/backend/internal/agent"
	"github.com/kalaha/backend/internal/store"
	"github.com/kalaha/backend/internal/training"
)

// Run is the live, in-memory view of a training session.
type Run struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Status      string               `json:"status"`
	Hyperparams training.Hyperparams `json:"hyperparams"`
	Metrics     []training.Metric    `json:"metrics"`
	Error       string               `json:"error,omitempty"`
	CreatedAt   time.Time            `json:"createdAt"`

	cancel      context.CancelFunc
	trainer     *training.Trainer
	subscribers map[chan training.Metric]struct{}
	mu          sync.RWMutex
}

// Manager owns all active and completed training runs for the process.
type Manager struct {
	mu    sync.RWMutex
	runs  map[string]*Run
	store store.Store
}

// New creates a Manager that persists finished runs to the given store.
func New(st store.Store) *Manager {
	return &Manager{runs: make(map[string]*Run), store: st}
}

// Start launches a new training run in the background and returns its handle.
func (m *Manager) Start(name string, hp training.Hyperparams) *Run {
	ctx, cancel := context.WithCancel(context.Background())
	tr := training.New(hp)
	r := &Run{
		ID:          uuid.NewString(),
		Name:        name,
		Status:      "running",
		Hyperparams: hp,
		CreatedAt:   time.Now(),
		cancel:      cancel,
		trainer:     tr,
		subscribers: make(map[chan training.Metric]struct{}),
	}

	m.mu.Lock()
	m.runs[r.ID] = r
	m.mu.Unlock()

	go m.execute(ctx, r)
	return r
}

func (m *Manager) execute(ctx context.Context, r *Run) {
	r.trainer.Run(ctx, func(metric training.Metric) {
		r.mu.Lock()
		r.Metrics = append(r.Metrics, metric)
		subs := make([]chan training.Metric, 0, len(r.subscribers))
		for ch := range r.subscribers {
			subs = append(subs, ch)
		}
		r.mu.Unlock()
		for _, ch := range subs {
			select {
			case ch <- metric:
			default: // never block training on a slow client
			}
		}
	})

	r.mu.Lock()
	if ctx.Err() != nil && r.Status == "running" {
		r.Status = "cancelled"
	} else if r.Status == "running" {
		r.Status = "done"
	}
	for ch := range r.subscribers {
		close(ch)
	}
	r.subscribers = make(map[chan training.Metric]struct{})
	r.mu.Unlock()

	m.persist(r)
}

func (m *Manager) persist(r *Run) {
	if m.store == nil {
		return
	}
	hp, _ := json.Marshal(r.Hyperparams)
	r.mu.RLock()
	metrics, _ := json.Marshal(r.Metrics)
	r.mu.RUnlock()
	_ = m.store.SaveRun(context.Background(), &store.Run{
		ID:          r.ID,
		Name:        r.Name,
		Status:      r.Status,
		Hyperparams: hp,
		Metrics:     metrics,
		Error:       r.Error,
		CreatedAt:   r.CreatedAt,
	})
}

// Subscribe registers a channel that receives every future metric for the run.
// The returned cancel func unsubscribes and drains the channel.
func (m *Manager) Subscribe(id string) (<-chan training.Metric, func(), bool) {
	r, ok := m.Get(id)
	if !ok {
		return nil, nil, false
	}
	ch := make(chan training.Metric, 64)
	r.mu.Lock()
	if r.Status != "running" {
		r.mu.Unlock()
		close(ch)
		return ch, func() {}, true
	}
	r.subscribers[ch] = struct{}{}
	r.mu.Unlock()
	cancel := func() {
		r.mu.Lock()
		if _, ok := r.subscribers[ch]; ok {
			delete(r.subscribers, ch)
			close(ch)
		}
		r.mu.Unlock()
	}
	return ch, cancel, true
}

// Get returns a run by ID.
func (m *Manager) Get(id string) (*Run, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.runs[id]
	return r, ok
}

// List returns all in-memory runs.
func (m *Manager) List() []*Run {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Run, 0, len(m.runs))
	for _, r := range m.runs {
		out = append(out, r)
	}
	return out
}

// Cancel stops a running training session.
func (m *Manager) Cancel(id string) bool {
	r, ok := m.Get(id)
	if !ok {
		return false
	}
	r.cancel()
	return true
}

// Snapshot returns the current network of a run wrapped as a greedy agent, and
// its summary win rates from the latest metric.
func (m *Manager) Snapshot(id string) (*agent.MLP, training.Metric, bool) {
	r, ok := m.Get(id)
	if !ok {
		return nil, training.Metric{}, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	var last training.Metric
	if len(r.Metrics) > 0 {
		last = r.Metrics[len(r.Metrics)-1]
	}
	return r.trainer.Policy.Net.Clone(), last, true
}
