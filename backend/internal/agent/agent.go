// Package agent defines Kalaha-playing strategies, ranging from simple
// baselines to a trainable neural network policy.
package agent

import (
	"github.com/kalaha/backend/internal/game"
)

// Agent chooses a move for the player whose turn it is in the given state.
type Agent interface {
	// SelectMove returns a player-relative pit index (0..PitsPerPlayer-1) that
	// must be one of state.LegalMoves(). The caller guarantees the game is not
	// over and at least one legal move exists.
	SelectMove(state *game.State) int
	// Name is a human-readable identifier for analytics and UIs.
	Name() string
}

// Encode produces a fixed-length feature vector for a neural agent, always from
// the perspective of the player to move. The current player's six pits come
// first, then their store, then the opponent's six pits and store. Values are
// normalised by the total number of seeds on the board so the network input is
// scale-independent.
func Encode(s *game.State) []float64 {
	const n = game.BoardSize
	out := make([]float64, n)

	total := 0
	for _, v := range s.Board {
		total += v
	}
	if total == 0 {
		total = 1
	}
	inv := 1.0 / float64(total)

	me := s.Turn
	// Layout from current player's perspective.
	myStart := 0
	oppStart := game.PitsPerPlayer + 1
	if me == game.Player1 {
		myStart, oppStart = oppStart, myStart
	}

	idx := 0
	// My six pits + store.
	for i := 0; i < game.PitsPerPlayer+1; i++ {
		out[idx] = float64(s.Board[myStart+i]) * inv
		idx++
	}
	// Opponent six pits + store.
	for i := 0; i < game.PitsPerPlayer+1; i++ {
		out[idx] = float64(s.Board[oppStart+i]) * inv
		idx++
	}
	return out
}

// InputSize is the length of the vector produced by Encode.
const InputSize = game.BoardSize

// OutputSize is the number of policy outputs (one per playable pit).
const OutputSize = game.PitsPerPlayer
