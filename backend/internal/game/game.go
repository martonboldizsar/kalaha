// Package game implements the rules and state of the Kalaha (Mancala) board game.
//
// Board layout (canonical, 14 cells):
//
//	      <-  P1 pits  ->
//	   12  11  10  9   8   7
//	13                       6      13 = P1 store, 6 = P0 store
//	   0   1   2   3   4   5
//	      ->  P0 pits  <-
//
// Cells 0..5  : player 0's pits
// Cell  6     : player 0's store (kalaha)
// Cells 7..12 : player 1's pits
// Cell  13    : player 1's store (kalaha)
//
// Sowing is counter-clockwise (increasing index, wrapping at 14). A player
// never drops a seed in the opponent's store.
package game

import (
	"errors"
	"fmt"
)

const (
	// PitsPerPlayer is the number of playable pits each player owns.
	PitsPerPlayer = 6
	// DefaultSeeds is the number of seeds placed in each pit at the start.
	DefaultSeeds = 4
	// BoardSize is the total number of cells on the board.
	BoardSize = 2*PitsPerPlayer + 2

	store0 = PitsPerPlayer       // index 6
	store1 = 2*PitsPerPlayer + 1 // index 13
)

// Player identifies one of the two players.
type Player int

const (
	Player0 Player = 0
	Player1 Player = 1
)

// Opponent returns the other player.
func (p Player) Opponent() Player {
	if p == Player0 {
		return Player1
	}
	return Player0
}

func (p Player) String() string {
	return fmt.Sprintf("P%d", int(p))
}

var (
	// ErrGameOver is returned when a move is attempted on a finished game.
	ErrGameOver = errors.New("game is over")
	// ErrInvalidPit is returned when the pit index is outside the player's pits.
	ErrInvalidPit = errors.New("pit index is out of range for the player")
	// ErrEmptyPit is returned when the chosen pit has no seeds to sow.
	ErrEmptyPit = errors.New("cannot sow from an empty pit")
)

// State holds the full, immutable-by-convention state of a Kalaha game.
type State struct {
	Board  [BoardSize]int `json:"board"`
	Turn   Player         `json:"turn"`
	Over   bool           `json:"over"`
	Winner *Player        `json:"winner"` // nil while playing or on a draw
}

// New returns a fresh game with the standard initial position.
func New() *State {
	return NewWithSeeds(DefaultSeeds)
}

// NewWithSeeds returns a fresh game seeding each pit with the given count.
func NewWithSeeds(seeds int) *State {
	s := &State{Turn: Player0}
	for i := 0; i < BoardSize; i++ {
		s.Board[i] = seeds
	}
	s.Board[store0] = 0
	s.Board[store1] = 0
	return s
}

// Clone returns a deep copy of the state, safe to mutate independently.
func (s *State) Clone() *State {
	c := *s
	if s.Winner != nil {
		w := *s.Winner
		c.Winner = &w
	}
	return &c
}

// FromBoard reconstructs a state from a raw board and side to move, recomputing
// whether the game has already ended. It validates the board length.
func FromBoard(board []int, turn Player) (*State, error) {
	if len(board) != BoardSize {
		return nil, fmt.Errorf("board must have %d cells, got %d", BoardSize, len(board))
	}
	s := &State{Turn: turn}
	for i := 0; i < BoardSize; i++ {
		if board[i] < 0 {
			return nil, fmt.Errorf("cell %d is negative", i)
		}
		s.Board[i] = board[i]
	}
	s.checkAndApplyEnd()
	return s, nil
}

// storeOf returns the board index of the given player's store.
func storeOf(p Player) int {
	if p == Player0 {
		return store0
	}
	return store1
}

// pitRange returns the inclusive start and end board indices of a player's pits.
func pitRange(p Player) (start, end int) {
	if p == Player0 {
		return 0, PitsPerPlayer - 1
	}
	return PitsPerPlayer + 1, 2 * PitsPerPlayer
}

// boardIndex converts a player-relative pit (0..5) to a board cell index.
func boardIndex(p Player, pit int) int {
	if p == Player0 {
		return pit
	}
	return PitsPerPlayer + 1 + pit
}

// LegalMoves returns the player-relative pit indices (0..5) that can be played
// by the player whose turn it is. It is empty when the game is over.
func (s *State) LegalMoves() []int {
	if s.Over {
		return nil
	}
	start, _ := pitRange(s.Turn)
	moves := make([]int, 0, PitsPerPlayer)
	for pit := 0; pit < PitsPerPlayer; pit++ {
		if s.Board[start+pit] > 0 {
			moves = append(moves, pit)
		}
	}
	return moves
}

// MoveResult describes the outcome of applying a move.
type MoveResult struct {
	ExtraTurn bool // the mover lands in their own store and plays again
	Captured  int  // seeds captured into the store this move
	Over      bool // the game ended as a result of this move
}

// Apply mutates the state by sowing the seeds from the given player-relative
// pit (0..5) for the player whose turn it is. It updates the turn, captures,
// and end-of-game sweep. The pit is validated and an error is returned on an
// illegal move, leaving the state unchanged.
func (s *State) Apply(pit int) (MoveResult, error) {
	if s.Over {
		return MoveResult{}, ErrGameOver
	}
	if pit < 0 || pit >= PitsPerPlayer {
		return MoveResult{}, ErrInvalidPit
	}

	mover := s.Turn
	idx := boardIndex(mover, pit)
	seeds := s.Board[idx]
	if seeds == 0 {
		return MoveResult{}, ErrEmptyPit
	}

	oppStore := storeOf(mover.Opponent())
	myStore := storeOf(mover)

	s.Board[idx] = 0
	pos := idx
	for seeds > 0 {
		pos = (pos + 1) % BoardSize
		if pos == oppStore {
			continue // never sow into opponent's store
		}
		s.Board[pos]++
		seeds--
	}

	res := MoveResult{}

	// Extra turn: last seed landed in the mover's own store.
	if pos == myStore {
		res.ExtraTurn = true
	} else if isOwnPit(mover, pos) && s.Board[pos] == 1 {
		// Capture: last seed landed in an own, previously empty pit.
		opp := oppositePit(pos)
		if s.Board[opp] > 0 {
			captured := s.Board[opp] + 1
			s.Board[opp] = 0
			s.Board[pos] = 0
			s.Board[myStore] += captured
			res.Captured = captured
		}
	}

	// Determine the next turn before checking for end-of-game.
	if !res.ExtraTurn {
		s.Turn = mover.Opponent()
	}

	if s.checkAndApplyEnd() {
		res.Over = true
	}
	return res, nil
}

// isOwnPit reports whether board cell pos is one of player p's playable pits.
func isOwnPit(p Player, pos int) bool {
	start, end := pitRange(p)
	return pos >= start && pos <= end
}

// oppositePit returns the board index of the pit facing pos across the board.
func oppositePit(pos int) int {
	return 2*PitsPerPlayer - pos
}

// sideEmpty reports whether all of the player's playable pits are empty.
func (s *State) sideEmpty(p Player) bool {
	start, end := pitRange(p)
	for i := start; i <= end; i++ {
		if s.Board[i] > 0 {
			return false
		}
	}
	return true
}

// checkAndApplyEnd ends the game if either side is empty, sweeping the
// remaining seeds into their owner's store and deciding the winner.
func (s *State) checkAndApplyEnd() bool {
	if s.Over {
		return true
	}
	if !s.sideEmpty(Player0) && !s.sideEmpty(Player1) {
		return false
	}

	// Sweep each player's remaining seeds into their own store.
	for _, p := range []Player{Player0, Player1} {
		start, end := pitRange(p)
		st := storeOf(p)
		for i := start; i <= end; i++ {
			s.Board[st] += s.Board[i]
			s.Board[i] = 0
		}
	}

	s.Over = true
	switch {
	case s.Board[store0] > s.Board[store1]:
		w := Player0
		s.Winner = &w
	case s.Board[store1] > s.Board[store0]:
		w := Player1
		s.Winner = &w
	default:
		s.Winner = nil // draw
	}
	return true
}

// Score returns the current store totals for each player.
func (s *State) Score() (p0, p1 int) {
	return s.Board[store0], s.Board[store1]
}

// Store returns the seeds currently in the given player's store.
func (s *State) Store(p Player) int {
	return s.Board[storeOf(p)]
}
