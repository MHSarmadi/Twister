package twister

import (
	"github.com/MHSarmadi/Twister/internal"
)

// # The Twister Package
type Twister struct {
	s internal.State1600
}

// Only for experimental and debugging purposes.
func NewTwister_64bitSeed(seed uint64) *Twister {
	s := &Twister{}
	s.s.Inject(seed, 0)
	s.s.Permute(1)

	return s
}

var inject_indices [5]int = [5]int{0x00, 0x06, 0x0B, 0x12, 0x16}

// Safe for production use.
func NewTwister_320bitSeed(seed [5]uint64) *Twister {
	s := &Twister{}

	for i, x := range seed {
		s.s.Inject(x, inject_indices[i])
	}

	s.Permute()

	return s
}

const rounds int = 4

// # Permutes an a total of 16 full permutations on the state.
//
// Note: Always Wipe the state right after you are finished with the state.
func (s *Twister) Permute() {
	s.s.Permute(rounds) // commits 4 * rounds of full permutations
}

// # Injects the input x to the specified location of the state.
//
// Allowed range: [0,25)
func (s *Twister) Inject(x uint64, at int) {
	if at < 0 || at >= 25 {
		panic("Twister: Invalid index")
	}
	s.s.Inject(x, at)
}

// # Reads the state at the specified location
//
// Allowed range: [0,25)
func (s *Twister) Read(at int) uint64 {
	if at < 0 || at >= 25 {
		panic("Twister: Invalid index")
	}
	return s.s.Read(at)
}

// # ALWAYS WIPE RIGHT AFTER YOU ARE FINISHED WITH THE STATE.
func (s *Twister) Wipe() {
	s.s.Wipe()
}
