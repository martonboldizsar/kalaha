package api

import (
	"net/http"

	"github.com/kalaha/backend/internal/agent"
	"github.com/kalaha/backend/internal/game"
)

// moveRequest is the body for AI move and analysis endpoints.
type moveRequest struct {
	Board   []int  `json:"board"`
	Turn    int    `json:"turn"`
	AgentID string `json:"agentId,omitempty"`
	Depth   int    `json:"depth,omitempty"`
}

func (req moveRequest) state() (*game.State, error) {
	turn := game.Player0
	if req.Turn == 1 {
		turn = game.Player1
	}
	return game.FromBoard(req.Board, turn)
}

// loadAgent returns a greedy agent: a saved policy network if agentID is set,
// otherwise a minimax search of the requested (clamped) depth.
func (s *Server) loadAgent(r *http.Request, agentID string, depth int) (agent.Agent, error) {
	if agentID != "" {
		rec, err := s.store.GetAgent(r.Context(), agentID)
		if err != nil {
			return nil, err
		}
		return agent.PolicyFromSnapshot(rec.Network)
	}
	if depth < 1 {
		depth = 6
	}
	if depth > 12 {
		depth = 12
	}
	return agent.NewMinimax(depth), nil
}

// handleAIMove returns the move an AI opponent would play in the given position.
func (s *Server) handleAIMove(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	st, err := req.state()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if st.Over || len(st.LegalMoves()) == 0 {
		writeError(w, http.StatusBadRequest, "no legal moves in this position")
		return
	}
	ai, err := s.loadAgent(r, req.AgentID, req.Depth)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	pit := ai.SelectMove(st)

	preview := st.Clone()
	res, _ := preview.Apply(pit)
	writeJSON(w, http.StatusOK, map[string]any{
		"pit":       pit,
		"extraTurn": res.ExtraTurn,
		"captured":  res.Captured,
		"state":     preview,
	})
}

// moveAnalysis describes one candidate move for the insights view.
type moveAnalysis struct {
	Pit         int     `json:"pit"`
	Probability float64 `json:"probability"` // policy prob (0 if no agent)
	Value       float64 `json:"value"`       // minimax store-difference value
	ExtraTurn   bool    `json:"extraTurn"`
	Captured    int     `json:"captured"`
}

// handleAnalyze scores every legal move so the UI can explain agent behaviour:
// the policy's preference (probability) and a search-based value per move.
func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	st, err := req.state()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	legal := st.LegalMoves()
	if st.Over || len(legal) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"moves": []moveAnalysis{}, "over": st.Over})
		return
	}

	// Optional policy distribution from a saved agent.
	var dist []float64
	if req.AgentID != "" {
		rec, err := s.store.GetAgent(r.Context(), req.AgentID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		p, err := agent.PolicyFromSnapshot(rec.Network)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		dist = p.Distribution(st)
	}

	depth := req.Depth
	if depth < 1 {
		depth = 6
	}
	mm := agent.NewMinimax(depth)

	out := make([]moveAnalysis, 0, len(legal))
	for _, pit := range legal {
		child := st.Clone()
		res, _ := child.Apply(pit)
		a := moveAnalysis{
			Pit:       pit,
			Value:     mm.Evaluate(child, st.Turn),
			ExtraTurn: res.ExtraTurn,
			Captured:  res.Captured,
		}
		if dist != nil {
			a.Probability = dist[pit]
		}
		out = append(out, a)
	}
	writeJSON(w, http.StatusOK, map[string]any{"moves": out, "turn": int(st.Turn)})
}
