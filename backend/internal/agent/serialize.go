package agent

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

// MarshalJSON-friendly: MLP fields are already exported, so a network can be
// serialised directly. These helpers add validation and a stable wrapper.

// Snapshot is the persisted form of a trained network plus its metadata.
type Snapshot struct {
	Version int    `json:"version"`
	Net     *MLP   `json:"net"`
	Notes   string `json:"notes,omitempty"`
}

// Save serialises the network to JSON bytes.
func (m *MLP) Save() ([]byte, error) {
	return json.Marshal(Snapshot{Version: 1, Net: m})
}

// LoadMLP reconstructs a network from JSON produced by Save and validates that
// its parameter shapes are internally consistent.
func LoadMLP(data []byte) (*MLP, error) {
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Net == nil {
		return nil, fmt.Errorf("snapshot has no network")
	}
	m := s.Net
	if len(m.Sizes) < 2 {
		return nil, fmt.Errorf("network needs at least an input and output layer")
	}
	if len(m.Weights) != len(m.Sizes)-1 || len(m.Biases) != len(m.Sizes)-1 {
		return nil, fmt.Errorf("layer count mismatch")
	}
	for l := range m.Weights {
		in, out := m.Sizes[l], m.Sizes[l+1]
		if len(m.Weights[l]) != in*out {
			return nil, fmt.Errorf("layer %d weight size %d, want %d", l, len(m.Weights[l]), in*out)
		}
		if len(m.Biases[l]) != out {
			return nil, fmt.Errorf("layer %d bias size %d, want %d", l, len(m.Biases[l]), out)
		}
	}
	if m.Sizes[0] != InputSize || m.Sizes[len(m.Sizes)-1] != OutputSize {
		return nil, fmt.Errorf("network IO is %d->%d, want %d->%d",
			m.Sizes[0], m.Sizes[len(m.Sizes)-1], InputSize, OutputSize)
	}
	return m, nil
}

// PolicyFromSnapshot loads a network and wraps it in a greedy policy agent.
func PolicyFromSnapshot(data []byte) (*Policy, error) {
	net, err := LoadMLP(data)
	if err != nil {
		return nil, err
	}
	p := FromNet(net, rand.Int63())
	p.Explore = false
	return p, nil
}
