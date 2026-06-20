// Package training implements self-play reinforcement learning for Kalaha
// policy networks using the REINFORCE (Monte-Carlo policy gradient) algorithm
// with a batch-mean baseline for variance reduction.
package training

import (
	"context"
	"math"
	"math/rand"

	"github.com/kalaha/backend/internal/agent"
	"github.com/kalaha/backend/internal/game"
)

// Hyperparams are the tunable knobs exposed to the Agent Lab UI. They control
// both the network architecture and the optimisation procedure.
type Hyperparams struct {
	Hidden       []int            `json:"hidden"`       // hidden-layer widths
	Activation   agent.Activation `json:"activation"`   // relu | tanh
	LearningRate float64          `json:"learningRate"` // gradient-descent step
	Gamma        float64          `json:"gamma"`        // reward discount factor
	Temperature  float64          `json:"temperature"`  // exploration softmax temp
	Episodes     int              `json:"episodes"`     // total self-play games
	BatchSize    int              `json:"batchSize"`    // games per gradient update
	EvalEvery    int              `json:"evalEvery"`    // episodes between evals
	EvalGames    int              `json:"evalGames"`    // games per evaluation
	MaxPlies     int              `json:"maxPlies"`     // safety cap on game length
	Seed         int64            `json:"seed"`
}

// Defaults returns a sensible starting configuration.
func Defaults() Hyperparams {
	return Hyperparams{
		Hidden:       []int{64, 32},
		Activation:   agent.ReLU,
		LearningRate: 0.05,
		Gamma:        0.98,
		Temperature:  1.0,
		Episodes:     3000,
		BatchSize:    16,
		EvalEvery:    150,
		EvalGames:    100,
		MaxPlies:     300,
		Seed:         1,
	}
}

// Metric is a single point on the training curves shown in the dashboard.
type Metric struct {
	Episode        int     `json:"episode"`
	Loss           float64 `json:"loss"`
	AvgReturn      float64 `json:"avgReturn"`
	Entropy        float64 `json:"entropy"`
	AvgGameLength  float64 `json:"avgGameLength"`
	WinRateRandom  float64 `json:"winRateRandom"`
	WinRateMinimax float64 `json:"winRateMinimax"`
}

// Trainer owns the policy under training and drives the optimisation loop.
type Trainer struct {
	HP     Hyperparams
	Policy *agent.Policy
	rng    *rand.Rand
}

// New constructs a Trainer with a freshly initialised policy network.
func New(hp Hyperparams) *Trainer {
	if hp.BatchSize < 1 {
		hp.BatchSize = 1
	}
	if hp.MaxPlies < 1 {
		hp.MaxPlies = 300
	}
	p := agent.NewPolicy(hp.Hidden, hp.Activation, hp.Seed)
	p.Explore = true
	p.Temp = hp.Temperature
	return &Trainer{HP: hp, Policy: p, rng: rand.New(rand.NewSource(hp.Seed))}
}

// step records one move taken during a self-play game.
type step struct {
	input  []float64
	legal  []int
	action int
	mover  game.Player
}

// Run executes the training loop, invoking onMetric after each evaluation. It
// stops early if the context is cancelled. The returned slice contains every
// emitted metric for convenience.
func (t *Trainer) Run(ctx context.Context, onMetric func(Metric)) []Metric {
	var metrics []Metric
	grads := t.Policy.Net.NewGradients()

	var batchSteps []step
	var batchReturns []float64
	var (
		sumLoss, sumReturn, sumEntropy, sumLen float64
		decisionCount                          float64
		batchGames                             int
	)

	flush := func(episode int) {
		if batchGames == 0 {
			return
		}
		// Baseline: mean return across the batch reduces gradient variance.
		var mean float64
		for _, r := range batchReturns {
			mean += r
		}
		mean /= float64(len(batchReturns))

		net := t.Policy.Net
		for i, s := range batchSteps {
			adv := batchReturns[i] - mean
			logits := net.Logits(s.input)
			p := agent.Softmax(logits, s.legal)
			dLogits := make([]float64, len(logits))
			for _, mv := range s.legal {
				dLogits[mv] = adv * p[mv]
			}
			dLogits[s.action] -= adv
			net.Backprop(s.input, dLogits, grads)
		}
		net.Apply(grads, t.HP.LearningRate, len(batchSteps))

		batchSteps = batchSteps[:0]
		batchReturns = batchReturns[:0]
		batchGames = 0
	}

	for ep := 1; ep <= t.HP.Episodes; ep++ {
		select {
		case <-ctx.Done():
			return metrics
		default:
		}

		steps, outcome, plies := t.playSelfPlay()
		ret := t.computeReturns(steps, outcome)
		batchSteps = append(batchSteps, steps...)
		batchReturns = append(batchReturns, ret...)
		batchGames++
		sumLen += float64(plies)
		for i, s := range steps {
			sumEntropy += entropy(t.Policy.Net, s)
			sumLoss += math.Abs(ret[i])
			sumReturn += ret[i]
			decisionCount++
		}

		if batchGames >= t.HP.BatchSize {
			flush(ep)
		}

		if t.HP.EvalEvery > 0 && ep%t.HP.EvalEvery == 0 {
			flush(ep)
			n := float64(t.HP.EvalEvery)
			m := Metric{
				Episode:        ep,
				Loss:           safeDiv(sumLoss, decisionCount),
				AvgReturn:      safeDiv(sumReturn, decisionCount),
				Entropy:        safeDiv(sumEntropy, decisionCount),
				AvgGameLength:  sumLen / n,
				WinRateRandom:  t.evaluate(agent.NewRandom(t.rng.Int63()), t.HP.EvalGames),
				WinRateMinimax: t.evaluate(agent.NewMinimax(3), maxInt(10, t.HP.EvalGames/5)),
			}
			metrics = append(metrics, m)
			if onMetric != nil {
				onMetric(m)
			}
			sumLoss, sumReturn, sumEntropy, sumLen = 0, 0, 0, 0
			decisionCount = 0
		}
	}
	flush(t.HP.Episodes)
	return metrics
}

// entropy returns the Shannon entropy of the policy's masked move distribution
// at a recorded step; higher values mean more exploration.
func entropy(net *agent.MLP, s step) float64 {
	p := agent.Softmax(net.Logits(s.input), s.legal)
	var h float64
	for _, mv := range s.legal {
		if p[mv] > 0 {
			h -= p[mv] * math.Log(p[mv])
		}
	}
	return h
}

// playSelfPlay runs one game where the policy plays both sides, returning the
// recorded steps, the final outcome from Player0's view (+1/0/-1), and length.
func (t *Trainer) playSelfPlay() ([]step, float64, int) {
	s := game.New()
	var steps []step
	plies := 0
	for !s.Over && plies < t.HP.MaxPlies {
		legal := s.LegalMoves()
		if len(legal) == 0 {
			break
		}
		input := agent.Encode(s)
		action := t.Policy.SelectMove(s)
		steps = append(steps, step{input: input, legal: legal, action: action, mover: s.Turn})
		s.Apply(action)
		plies++
	}
	return steps, outcomeFor(s, game.Player0), plies
}

// computeReturns assigns each step a discounted return from the moving player's
// own perspective, so a single network learns to play both seats.
func (t *Trainer) computeReturns(steps []step, p0Outcome float64) []float64 {
	rets := make([]float64, len(steps))
	for i, s := range steps {
		reward := p0Outcome
		if s.mover == game.Player1 {
			reward = -p0Outcome
		}
		// Discount by distance to the end of the game.
		dist := len(steps) - 1 - i
		rets[i] = reward * math.Pow(t.HP.Gamma, float64(dist))
	}
	return rets
}

// evaluate plays the (greedy) trained policy against opp for n games, alternating
// who moves first, and returns the policy's win rate in [0,1] (draws = 0.5).
func (t *Trainer) evaluate(opp agent.Agent, n int) float64 {
	greedy := agent.FromNet(t.Policy.Net, 1)
	greedy.Explore = false
	var score float64
	for i := 0; i < n; i++ {
		policyIsP0 := i%2 == 0
		var p0, p1 agent.Agent
		if policyIsP0 {
			p0, p1 = greedy, opp
		} else {
			p0, p1 = opp, greedy
		}
		out := playMatch(p0, p1, t.HP.MaxPlies)
		switch {
		case out == 0:
			score += 0.5
		case (out > 0) == policyIsP0:
			score += 1
		}
	}
	if n == 0 {
		return 0
	}
	return score / float64(n)
}

// playMatch plays a full game between two agents and returns +1 if Player0 won,
// -1 if Player1 won, and 0 for a draw.
func playMatch(p0, p1 agent.Agent, maxPlies int) float64 {
	s := game.New()
	plies := 0
	for !s.Over && plies < maxPlies {
		if len(s.LegalMoves()) == 0 {
			break
		}
		if s.Turn == game.Player0 {
			s.Apply(p0.SelectMove(s))
		} else {
			s.Apply(p1.SelectMove(s))
		}
		plies++
	}
	return outcomeFor(s, game.Player0)
}

func outcomeFor(s *game.State, p game.Player) float64 {
	if !s.Over {
		// Decide by current store difference if capped.
		d := s.Store(p) - s.Store(p.Opponent())
		switch {
		case d > 0:
			return 1
		case d < 0:
			return -1
		default:
			return 0
		}
	}
	if s.Winner == nil {
		return 0
	}
	if *s.Winner == p {
		return 1
	}
	return -1
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
