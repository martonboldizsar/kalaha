package agent

import (
	"math/rand"

	"github.com/kalaha/backend/internal/game"
)

// Policy is a neural-network agent. Its network maps an encoded board to a
// probability distribution over the six pits; illegal pits are masked out.
// During play it can act greedily (argmax) or stochastically (sample), the
// latter being used to explore while training.
type Policy struct {
	Net     *MLP
	Explore bool    // sample from the distribution instead of taking the argmax
	Temp    float64 // softmax temperature when exploring (1.0 = unscaled)
	ID      string  // identifier for analytics / persistence
	rng     *rand.Rand
}

// NewPolicy builds a policy agent. hidden lists the hidden-layer widths.
func NewPolicy(hidden []int, act Activation, seed int64) *Policy {
	rng := rand.New(rand.NewSource(seed))
	sizes := make([]int, 0, len(hidden)+2)
	sizes = append(sizes, InputSize)
	sizes = append(sizes, hidden...)
	sizes = append(sizes, OutputSize)
	return &Policy{
		Net:  NewMLP(sizes, act, rng),
		Temp: 1.0,
		rng:  rng,
	}
}

// FromNet wraps an existing network as a policy agent.
func FromNet(net *MLP, seed int64) *Policy {
	return &Policy{Net: net, Temp: 1.0, rng: rand.New(rand.NewSource(seed))}
}

// Name implements Agent.
func (p *Policy) Name() string {
	if p.ID != "" {
		return p.ID
	}
	return "policy-net"
}

// Distribution returns the masked move probabilities for the current state.
func (p *Policy) Distribution(state *game.State) []float64 {
	logits := p.Net.Logits(Encode(state))
	if p.Temp > 0 && p.Temp != 1.0 {
		for i := range logits {
			logits[i] /= p.Temp
		}
	}
	return Softmax(logits, state.LegalMoves())
}

// SelectMove implements Agent.
func (p *Policy) SelectMove(state *game.State) int {
	legal := state.LegalMoves()
	dist := p.Distribution(state)

	if !p.Explore {
		best, bestP := legal[0], -1.0
		for _, mv := range legal {
			if dist[mv] > bestP {
				bestP, best = dist[mv], mv
			}
		}
		return best
	}

	// Sample from the masked distribution.
	r := p.rng.Float64()
	var cum float64
	for _, mv := range legal {
		cum += dist[mv]
		if r <= cum {
			return mv
		}
	}
	return legal[len(legal)-1]
}
