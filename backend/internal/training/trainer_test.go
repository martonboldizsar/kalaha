package training

import (
	"context"
	"testing"

	"github.com/kalaha/backend/internal/agent"
	"github.com/kalaha/backend/internal/game"
)

// TestTrainingImprovesVsRandom runs a short training session and checks that the
// learned policy beats a random player clearly more than half the time.
func TestTrainingImprovesVsRandom(t *testing.T) {
	hp := Defaults()
	hp.Episodes = 2000
	hp.EvalEvery = 2000
	hp.EvalGames = 200
	hp.Hidden = []int{48}
	hp.LearningRate = 0.05
	hp.Seed = 7

	tr := New(hp)
	var last Metric
	tr.Run(context.Background(), func(m Metric) { last = m })

	if last.Episode == 0 {
		t.Fatal("no metrics were produced")
	}
	if last.WinRateRandom <= 0.55 {
		t.Errorf("trained policy win rate vs random = %.2f, want > 0.55", last.WinRateRandom)
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	tr := New(Defaults())
	data, err := tr.Policy.Net.Save()
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}
	net, err := agent.LoadMLP(data)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	in := agent.Encode(game.New())
	a, b := tr.Policy.Net.Logits(in), net.Logits(in)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("logits differ after round trip at %d: %v vs %v", i, a[i], b[i])
		}
	}
}
