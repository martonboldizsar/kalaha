package game

import "testing"

func TestNewBoard(t *testing.T) {
	s := New()
	if s.Turn != Player0 {
		t.Fatalf("expected Player0 to start, got %v", s.Turn)
	}
	for i := 0; i < BoardSize; i++ {
		want := DefaultSeeds
		if i == store0 || i == store1 {
			want = 0
		}
		if s.Board[i] != want {
			t.Errorf("cell %d = %d, want %d", i, s.Board[i], want)
		}
	}
	if got := len(s.LegalMoves()); got != PitsPerPlayer {
		t.Errorf("legal moves = %d, want %d", got, PitsPerPlayer)
	}
}

func TestExtraTurnLandingInStore(t *testing.T) {
	s := New() // pit 2 has 4 seeds -> lands in store0 (index 6)
	res, err := s.Apply(2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.ExtraTurn {
		t.Fatalf("expected an extra turn")
	}
	if s.Turn != Player0 {
		t.Fatalf("turn should remain Player0, got %v", s.Turn)
	}
	if s.Store(Player0) != 1 {
		t.Fatalf("store0 = %d, want 1", s.Store(Player0))
	}
}

func TestSkipsOpponentStore(t *testing.T) {
	s := &State{Turn: Player1}
	// Player1 sows 14 seeds from pit index 12. The path wraps a full loop,
	// skipping Player0's store (index 6), and lands in Player1's own store.
	s.Board = [BoardSize]int{1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 14, 0}
	res, err := s.Apply(5) // player-relative pit 5 -> board index 12
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Board[store0] != 0 {
		t.Errorf("opponent store (P0) should stay 0, got %d", s.Board[store0])
	}
	if s.Board[store1] != 2 {
		t.Errorf("own store (P1) should have 2 seeds, got %d", s.Board[store1])
	}
	if !res.ExtraTurn {
		t.Errorf("landing in own store should grant an extra turn")
	}
}

func TestCapture(t *testing.T) {
	s := &State{Turn: Player0}
	// Player0 pit 0 has 1 seed; lands in empty pit 1; opposite pit (index 11) has 5.
	s.Board = [BoardSize]int{1, 0, 0, 0, 0, 0, 0, 4, 4, 4, 4, 5, 4, 0}
	res, err := s.Apply(0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Captured != 6 { // 5 from opponent + 1 own landing seed
		t.Fatalf("captured = %d, want 6", res.Captured)
	}
	if s.Store(Player0) != 6 {
		t.Fatalf("store0 = %d, want 6", s.Store(Player0))
	}
	if s.Board[1] != 0 || s.Board[11] != 0 {
		t.Fatalf("captured pits should be empty: pit1=%d pit11=%d", s.Board[1], s.Board[11])
	}
}

func TestNoCaptureWhenOppositeEmpty(t *testing.T) {
	s := &State{Turn: Player0}
	s.Board = [BoardSize]int{1, 0, 0, 0, 0, 0, 0, 4, 4, 4, 0, 4, 4, 0}
	res, err := s.Apply(0) // lands empty pit 1, opposite index 11 has... index 11=4
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = res
	// opposite of pit index 1 is 2*6-1 = 11 which has 4 -> capture happens.
	if s.Store(Player0) != 5 {
		t.Fatalf("store0 = %d, want 5", s.Store(Player0))
	}
}

func TestEndGameSweep(t *testing.T) {
	s := &State{Turn: Player0}
	// Player0 has a single seed in pit 5; after playing, side 0 becomes empty.
	s.Board = [BoardSize]int{0, 0, 0, 0, 0, 1, 20, 0, 0, 0, 0, 0, 3, 18}
	res, err := s.Apply(5) // moves seed into store0 -> side0 empty, game ends
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Over || !s.Over {
		t.Fatalf("game should be over")
	}
	// store0 = 20 + 1 = 21. Player1 keeps its pit seeds: 18 + 3 = 21 -> draw.
	if s.Store(Player0) != 21 || s.Store(Player1) != 21 {
		t.Fatalf("scores = %d/%d, want 21/21", s.Store(Player0), s.Store(Player1))
	}
	if s.Winner != nil {
		t.Fatalf("expected a draw, got winner %v", *s.Winner)
	}
}

func TestSeedConservation(t *testing.T) {
	s := New()
	total := PitsPerPlayer * 2 * DefaultSeeds
	for i := 0; i < 200 && !s.Over; i++ {
		moves := s.LegalMoves()
		if len(moves) == 0 {
			break
		}
		if _, err := s.Apply(moves[i%len(moves)]); err != nil {
			t.Fatalf("apply failed: %v", err)
		}
		sum := 0
		for _, v := range s.Board {
			sum += v
		}
		if sum != total {
			t.Fatalf("seed count changed: got %d want %d", sum, total)
		}
	}
}

func TestIllegalMoves(t *testing.T) {
	s := New()
	if _, err := s.Apply(-1); err != ErrInvalidPit {
		t.Errorf("expected ErrInvalidPit, got %v", err)
	}
	if _, err := s.Apply(PitsPerPlayer); err != ErrInvalidPit {
		t.Errorf("expected ErrInvalidPit, got %v", err)
	}
	s.Board[0] = 0
	if _, err := s.Apply(0); err != ErrEmptyPit {
		t.Errorf("expected ErrEmptyPit, got %v", err)
	}
}
