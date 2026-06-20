package agent

import (
	"math"

	"github.com/kalaha/backend/internal/game"
)

// Minimax plays Kalaha using depth-limited search with alpha-beta pruning. It
// is a strong, deterministic baseline to benchmark trained networks against.
type Minimax struct {
	Depth int
}

// NewMinimax returns a Minimax agent searching to the given ply depth.
func NewMinimax(depth int) *Minimax {
	if depth < 1 {
		depth = 1
	}
	return &Minimax{Depth: depth}
}

// Name implements Agent.
func (m *Minimax) Name() string { return "minimax" }

// Evaluate returns the searched value of a position from me's perspective,
// using the agent's configured depth. Positive favours me. It is used by the
// analytics endpoint to explain how good each candidate move is.
func (m *Minimax) Evaluate(s *game.State, me game.Player) float64 {
	return m.search(s, m.Depth, math.Inf(-1), math.Inf(1), me)
}

// SelectMove implements Agent.
func (m *Minimax) SelectMove(state *game.State) int {
	me := state.Turn
	bestMove := state.LegalMoves()[0]
	bestScore := math.Inf(-1)
	for _, mv := range state.LegalMoves() {
		child := state.Clone()
		child.Apply(mv)
		score := m.search(child, m.Depth-1, math.Inf(-1), math.Inf(1), me)
		if score > bestScore {
			bestScore = score
			bestMove = mv
		}
	}
	return bestMove
}

// search returns the value of the position from the perspective of `me`.
// Because Kalaha grants extra turns, the side to move is read from the state
// rather than alternating strictly with depth.
func (m *Minimax) search(s *game.State, depth int, alpha, beta float64, me game.Player) float64 {
	if s.Over || depth == 0 {
		return m.evaluate(s, me)
	}
	maximizing := s.Turn == me
	if maximizing {
		value := math.Inf(-1)
		for _, mv := range s.LegalMoves() {
			child := s.Clone()
			child.Apply(mv)
			value = math.Max(value, m.search(child, depth-1, alpha, beta, me))
			alpha = math.Max(alpha, value)
			if alpha >= beta {
				break
			}
		}
		return value
	}
	value := math.Inf(1)
	for _, mv := range s.LegalMoves() {
		child := s.Clone()
		child.Apply(mv)
		value = math.Min(value, m.search(child, depth-1, alpha, beta, me))
		beta = math.Min(beta, value)
		if alpha >= beta {
			break
		}
	}
	return value
}

// evaluate scores a position from `me`'s perspective using the store
// difference, with a large bonus for a decided game.
func (m *Minimax) evaluate(s *game.State, me game.Player) float64 {
	diff := float64(s.Store(me) - s.Store(me.Opponent()))
	if s.Over {
		if s.Winner != nil && *s.Winner == me {
			return 1000 + diff
		}
		if s.Winner != nil {
			return -1000 + diff
		}
		return diff // draw
	}
	return diff
}
