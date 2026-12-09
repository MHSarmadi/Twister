package internal

// # Commits one full round of totally 4 full permutations on the state
//
// Basically, every two semi-rounds commits a full permutation,
// so committing 8 semi-rounds is equivalent to 4 rounds.
func (s *State1600) Permute(rounds int) {
	for i := range rounds {
		s.Inject(uint64(i)+1, 0)

		s.Ξ1()
		s.Σ1()
		s.Γ2()
		s.Λ1()
		s.Ξ2()
		s.Σ2()
		s.Γ1()
		s.Λ2()
	}
}
