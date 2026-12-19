// Package twister implements the Twister 1600-bit experimental permutation.
package twister

import "github.com/MHSarmadi/Twister/internal"

// Twister owns one 1600-bit permutation state.
type Twister struct {
	s internal.State1600
}

// NewTwister_64bitSeed is retained for experimental and debugging use.
// It injects one 64-bit seed word and applies one outer round.
func NewTwister_64bitSeed(seed uint64) *Twister {
	s := &Twister{}
	s.s.Inject(seed, 0)
	s.s.Permute(1)
	return s
}

var injectIndices = [5]int{0x00, 0x06, 0x0B, 0x12, 0x16}

// NewTwister_320bitSeed injects five 64-bit words and applies the complete
// four-outer-round Twister permutation.
func NewTwister_320bitSeed(seed [5]uint64) *Twister {
	s := &Twister{}
	for i, word := range seed {
		s.s.Inject(word, injectIndices[i])
	}
	s.Permute()
	return s
}

const rounds = 4

// Permute applies four outer rounds (32 semi-round layers in total).
// Wipe the state when it is no longer needed.
func (s *Twister) Permute() {
	s.s.Permute(rounds)
}

// PermuteInverse exactly reverses one preceding Permute call.
// It does not reverse seed injection performed by a constructor.
func (s *Twister) PermuteInverse() {
	s.s.PermuteInverse(rounds)
}

// Inject adds x to the specified lane. Allowed range: [0,25).
func (s *Twister) Inject(x uint64, at int) {
	if at < 0 || at >= 25 {
		panic("Twister: invalid lane index")
	}
	s.s.Inject(x, at)
}

// Read returns the specified lane. Allowed range: [0,25).
func (s *Twister) Read(at int) uint64 {
	if at < 0 || at >= 25 {
		panic("Twister: invalid lane index")
	}
	return s.s.Read(at)
}

// Wipe clears the logical 1600-bit state. Go does not guarantee that all
// compiler/runtime copies of sensitive data are erased from process memory.
func (s *Twister) Wipe() {
	s.s.Wipe()
}
