package internal

// State1600 is Twister's 1600-bit permutation state (25 lanes × 64 bits).
type State1600 struct {
	v [stateLanes]uint64
}

func (s *State1600) Inject(x uint64, at int) {
	s.v[at] += x
}

func (s *State1600) Read(at int) uint64 {
	return s.v[at]
}

func (s *State1600) Wipe() {
	clear(s.v[:])
}
