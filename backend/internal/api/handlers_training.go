package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kalaha/backend/internal/store"
	"github.com/kalaha/backend/internal/training"
)

func (s *Server) handleTrainingDefaults(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, training.Defaults())
}

type startTrainingRequest struct {
	Name        string               `json:"name"`
	Hyperparams training.Hyperparams `json:"hyperparams"`
}

func (s *Server) handleStartTraining(w http.ResponseWriter, r *http.Request) {
	var req startTrainingRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateHyperparams(&req.Hyperparams); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" {
		req.Name = "run-" + time.Now().Format("2006-01-02-15:04:05")
	}
	run := s.training.Start(req.Name, req.Hyperparams)
	writeJSON(w, http.StatusCreated, run)
}

func (s *Server) handleListTraining(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.training.List())
}

func (s *Server) handleGetTraining(w http.ResponseWriter, r *http.Request) {
	run, ok := s.training.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "training run not found")
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) handleCancelTraining(w http.ResponseWriter, r *http.Request) {
	if !s.training.Cancel(r.PathValue("id")) {
		writeError(w, http.StatusNotFound, "training run not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelling"})
}

// handleTrainingStream streams live metrics as Server-Sent Events. It first
// replays the metrics gathered so far, then forwards new ones until the run
// finishes or the client disconnects.
func (s *Server) handleTrainingStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	run, ok := s.training.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "training run not found")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	sendEvent := func(event string, v any) {
		data, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
		flusher.Flush()
	}

	// Replay existing metrics.
	for _, m := range run.Metrics {
		sendEvent("metric", m)
	}

	ch, cancel, _ := s.training.Subscribe(run.ID)
	defer cancel()

	for {
		select {
		case <-r.Context().Done():
			return
		case m, ok := <-ch:
			if !ok {
				latest, _ := s.training.Get(run.ID)
				sendEvent("done", map[string]string{"status": latest.Status})
				return
			}
			sendEvent("metric", m)
		}
	}
}

type saveAgentRequest struct {
	Name string `json:"name"`
}

// handleSaveAgent snapshots a run's current network and persists it as a
// reusable agent that can be played against and analysed.
func (s *Server) handleSaveAgent(w http.ResponseWriter, r *http.Request) {
	var req saveAgentRequest
	if err := readJSON(r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id := r.PathValue("id")
	net, last, ok := s.training.Snapshot(id)
	if !ok {
		writeError(w, http.StatusNotFound, "training run not found")
		return
	}
	run, _ := s.training.Get(id)
	if req.Name == "" {
		req.Name = run.Name
	}

	netJSON, err := net.Save()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	hpJSON, _ := json.Marshal(run.Hyperparams)

	a := &store.Agent{
		ID:             uuid.NewString(),
		Name:           req.Name,
		Hyperparams:    hpJSON,
		Network:        netJSON,
		WinRateRandom:  last.WinRateRandom,
		WinRateMinimax: last.WinRateMinimax,
		Episodes:       last.Episode,
		CreatedAt:      time.Now(),
	}
	if err := s.store.SaveAgent(r.Context(), a); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

// --- agent CRUD ---

func (s *Server) handleListAgents(w http.ResponseWriter, r *http.Request) {
	agents, err := s.store.ListAgents(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if agents == nil {
		agents = []*store.Agent{}
	}
	writeJSON(w, http.StatusOK, agents)
}

func (s *Server) handleGetAgent(w http.ResponseWriter, r *http.Request) {
	a, err := s.store.GetAgent(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	err := s.store.DeleteAgent(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// validateHyperparams clamps and checks user-supplied training settings to keep
// runs safe and bounded.
func validateHyperparams(hp *training.Hyperparams) error {
	if len(hp.Hidden) == 0 {
		hp.Hidden = []int{64, 32}
	}
	for _, h := range hp.Hidden {
		if h < 1 || h > 512 {
			return fmt.Errorf("hidden layer width must be between 1 and 512")
		}
	}
	if len(hp.Hidden) > 4 {
		return fmt.Errorf("at most 4 hidden layers are supported")
	}
	if hp.Activation == "" {
		hp.Activation = training.Defaults().Activation
	}
	if hp.LearningRate <= 0 || hp.LearningRate > 1 {
		return fmt.Errorf("learningRate must be in (0, 1]")
	}
	if hp.Gamma <= 0 || hp.Gamma > 1 {
		return fmt.Errorf("gamma must be in (0, 1]")
	}
	if hp.Temperature <= 0 {
		hp.Temperature = 1
	}
	if hp.Episodes < 1 || hp.Episodes > 200000 {
		return fmt.Errorf("episodes must be between 1 and 200000")
	}
	if hp.BatchSize < 1 {
		hp.BatchSize = 16
	}
	if hp.EvalEvery < 1 {
		hp.EvalEvery = 100
	}
	if hp.EvalGames < 1 {
		hp.EvalGames = 50
	}
	if hp.MaxPlies < 1 {
		hp.MaxPlies = 300
	}
	return nil
}
