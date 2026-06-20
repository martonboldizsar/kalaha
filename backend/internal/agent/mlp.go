package agent

import (
	"math"
	"math/rand"
)

// Activation selects the non-linearity used on hidden layers.
type Activation string

const (
	ReLU Activation = "relu"
	Tanh Activation = "tanh"
)

// MLP is a fully-connected feed-forward network implemented from scratch so the
// whole training stack stays dependency-free and fully inspectable. The output
// layer is linear (logits); callers apply softmax with legal-move masking.
type MLP struct {
	Sizes      []int       `json:"sizes"`      // e.g. [14, 64, 32, 6]
	Activation Activation  `json:"activation"` // hidden-layer non-linearity
	Weights    [][]float64 `json:"weights"`    // per layer, row-major (out x in)
	Biases     [][]float64 `json:"biases"`     // per layer (out)
}

// NewMLP builds a network with the given layer sizes and He/Xavier-style init.
func NewMLP(sizes []int, act Activation, rng *rand.Rand) *MLP {
	if act == "" {
		act = ReLU
	}
	m := &MLP{Sizes: append([]int(nil), sizes...), Activation: act}
	for l := 1; l < len(sizes); l++ {
		in, out := sizes[l-1], sizes[l]
		w := make([]float64, in*out)
		b := make([]float64, out)
		// He initialisation works well for ReLU; fine for tanh too.
		scale := math.Sqrt(2.0 / float64(in))
		for i := range w {
			w[i] = rng.NormFloat64() * scale
		}
		m.Weights = append(m.Weights, w)
		m.Biases = append(m.Biases, b)
	}
	return m
}

// Clone returns an independent deep copy of the network.
func (m *MLP) Clone() *MLP {
	c := &MLP{Sizes: append([]int(nil), m.Sizes...), Activation: m.Activation}
	for l := range m.Weights {
		c.Weights = append(c.Weights, append([]float64(nil), m.Weights[l]...))
		c.Biases = append(c.Biases, append([]float64(nil), m.Biases[l]...))
	}
	return c
}

func (m *MLP) activate(x float64) float64 {
	if m.Activation == Tanh {
		return math.Tanh(x)
	}
	if x < 0 {
		return 0
	}
	return x
}

func (m *MLP) activateDeriv(x float64) float64 {
	if m.Activation == Tanh {
		t := math.Tanh(x)
		return 1 - t*t
	}
	if x < 0 {
		return 0
	}
	return 1
}

// forward runs the network and returns, per layer, the pre-activations (z) and
// activations (a). a[0] is the input itself; the final a is the logit vector.
func (m *MLP) forward(input []float64) (zs, as [][]float64) {
	as = append(as, input)
	a := input
	last := len(m.Weights) - 1
	for l := range m.Weights {
		in := m.Sizes[l]
		out := m.Sizes[l+1]
		z := make([]float64, out)
		na := make([]float64, out)
		w := m.Weights[l]
		b := m.Biases[l]
		for o := 0; o < out; o++ {
			sum := b[o]
			base := o * in
			for i := 0; i < in; i++ {
				sum += w[base+i] * a[i]
			}
			z[o] = sum
			if l == last {
				na[o] = sum // linear output layer
			} else {
				na[o] = m.activate(sum)
			}
		}
		zs = append(zs, z)
		as = append(as, na)
		a = na
	}
	return zs, as
}

// Logits returns the raw output vector for an input.
func (m *MLP) Logits(input []float64) []float64 {
	_, as := m.forward(input)
	return as[len(as)-1]
}

// Gradients holds accumulated parameter gradients matching an MLP's shape.
type Gradients struct {
	dW [][]float64
	dB [][]float64
}

// NewGradients allocates zeroed gradients for the network m.
func (m *MLP) NewGradients() *Gradients {
	g := &Gradients{}
	for l := range m.Weights {
		g.dW = append(g.dW, make([]float64, len(m.Weights[l])))
		g.dB = append(g.dB, make([]float64, len(m.Biases[l])))
	}
	return g
}

// Backprop accumulates gradients into g for a single example given the gradient
// of the loss with respect to the output logits (dLogits). It returns nothing;
// call repeatedly to sum over a batch, then Apply with the batch-averaged step.
func (m *MLP) Backprop(input, dLogits []float64, g *Gradients) {
	zs, as := m.forward(input)
	last := len(m.Weights) - 1

	// delta for the output layer is dLogits (linear activation).
	delta := append([]float64(nil), dLogits...)

	for l := last; l >= 0; l-- {
		in := m.Sizes[l]
		out := m.Sizes[l+1]
		aPrev := as[l]

		// Accumulate weight/bias gradients.
		for o := 0; o < out; o++ {
			g.dB[l][o] += delta[o]
			base := o * in
			d := delta[o]
			for i := 0; i < in; i++ {
				g.dW[l][base+i] += d * aPrev[i]
			}
		}

		if l == 0 {
			break
		}

		// Propagate delta to the previous layer.
		prevOut := m.Sizes[l]
		newDelta := make([]float64, prevOut)
		w := m.Weights[l]
		zPrev := zs[l-1]
		for i := 0; i < in; i++ {
			var sum float64
			for o := 0; o < out; o++ {
				sum += w[o*in+i] * delta[o]
			}
			newDelta[i] = sum * m.activateDeriv(zPrev[i])
		}
		delta = newDelta
	}
}

// Apply performs a gradient-descent step, scaling the accumulated gradients by
// lr/batch and subtracting them from the parameters. Gradients are zeroed.
func (m *MLP) Apply(g *Gradients, lr float64, batch int) {
	if batch < 1 {
		batch = 1
	}
	step := lr / float64(batch)
	for l := range m.Weights {
		w, dw := m.Weights[l], g.dW[l]
		for i := range w {
			w[i] -= step * dw[i]
			dw[i] = 0
		}
		b, db := m.Biases[l], g.dB[l]
		for i := range b {
			b[i] -= step * db[i]
			db[i] = 0
		}
	}
}

// Softmax returns a probability distribution over logits restricted to the
// given legal indices; illegal indices receive probability 0.
func Softmax(logits []float64, legal []int) []float64 {
	out := make([]float64, len(logits))
	maxL := math.Inf(-1)
	for _, i := range legal {
		if logits[i] > maxL {
			maxL = logits[i]
		}
	}
	var sum float64
	for _, i := range legal {
		e := math.Exp(logits[i] - maxL)
		out[i] = e
		sum += e
	}
	if sum == 0 {
		sum = 1
	}
	for _, i := range legal {
		out[i] /= sum
	}
	return out
}
