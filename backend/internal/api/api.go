// Package api wires the HTTP routes, middleware, and handlers for the Kalaha
// backend: single-player vs AI, agent management, training control, analytics,
// and the online-play WebSocket endpoint.
package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/kalaha/backend/internal/store"
	"github.com/kalaha/backend/internal/trainmgr"
	"github.com/kalaha/backend/internal/ws"
)

// Server bundles the dependencies shared by all handlers.
type Server struct {
	store    store.Store
	training *trainmgr.Manager
	hub      *ws.Hub
	origins  map[string]bool
}

// NewServer builds a Server and its dependencies.
func NewServer(st store.Store, allowedOrigins []string) *Server {
	origins := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		origins[o] = true
	}
	s := &Server{
		store:    st,
		training: trainmgr.New(st),
		origins:  origins,
	}
	s.hub = ws.NewHub(s.originAllowed)
	return s
}

// Handler returns the root HTTP handler with routes and middleware applied.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)

	// Single-player vs AI and position analysis.
	mux.HandleFunc("POST /api/ai/move", s.handleAIMove)
	mux.HandleFunc("POST /api/analyze", s.handleAnalyze)

	// Saved agents.
	mux.HandleFunc("GET /api/agents", s.handleListAgents)
	mux.HandleFunc("GET /api/agents/{id}", s.handleGetAgent)
	mux.HandleFunc("DELETE /api/agents/{id}", s.handleDeleteAgent)

	// Training control and analytics.
	mux.HandleFunc("GET /api/training/defaults", s.handleTrainingDefaults)
	mux.HandleFunc("POST /api/training", s.handleStartTraining)
	mux.HandleFunc("GET /api/training", s.handleListTraining)
	mux.HandleFunc("GET /api/training/{id}", s.handleGetTraining)
	mux.HandleFunc("GET /api/training/{id}/stream", s.handleTrainingStream)
	mux.HandleFunc("POST /api/training/{id}/cancel", s.handleCancelTraining)
	mux.HandleFunc("POST /api/training/{id}/save", s.handleSaveAgent)

	// Online play.
	mux.Handle("GET /ws/play", s.hub)

	return s.cors(mux)
}

func (s *Server) originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true // non-browser client
	}
	return s.origins[origin]
}

// cors applies permissive-but-scoped CORS headers and handles preflight.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && s.origins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC()})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
