package agent

import (
	"math/rand"

	"github.com/kalaha/backend/internal/game"
)

// Random selects uniformly among the legal moves. It is the weakest baseline
// and a useful opponent for measuring training progress.
type Random struct {
	rng *rand.Rand
}

// NewRandom returns a Random agent seeded with the given seed.
func NewRandom(seed int64) *Random {
	return &Random{rng: rand.New(rand.NewSource(seed))}
}

// SelectMove implements Agent.
func (r *Random) SelectMove(state *game.State) int {
	moves := state.LegalMoves()
	return moves[r.rng.Intn(len(moves))]
}

// Name implements Agent.
func (r *Random) Name() string { return "random" }
