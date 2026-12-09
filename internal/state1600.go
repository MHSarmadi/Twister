package internal

type State1600 struct {
	v [25]uint64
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
