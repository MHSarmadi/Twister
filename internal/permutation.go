package internal

// Permute applies rounds outer rounds. The hardcoded schedule repeats every
// four outer rounds; the injection constant continues to increase with the
// absolute round number, matching the original API's behavior.
func (s *State1600) Permute(rounds int) {
	for round := range rounds {
		s.v[0] += uint64(round) + 1
		s.applyOuterRound(round % outerRounds)
	}
}

// PermuteInverse exactly reverses Permute(rounds), including outer-round
// injection. The round count must match the corresponding forward operation.
func (s *State1600) PermuteInverse(rounds int) {
	for remaining := rounds; remaining > 0; remaining-- {
		round := remaining - 1
		s.applyOuterRoundInverse(round % outerRounds)
		s.v[0] -= uint64(round) + 1
	}
}

func (s *State1600) applyOuterRound(round int) {
	for layer := 0; layer < layerCount; layer++ {
		groups := &roundTables[round][layer]
		for group := 0; group < groupsPerLayer; group++ {
			s.quarterMarxAB2AB(groups[group])
		}
	}
}

func (s *State1600) applyOuterRoundInverse(round int) {
	for layer := layerCount - 1; layer >= 0; layer-- {
		groups := &roundTables[round][layer]
		for group := groupsPerLayer - 1; group >= 0; group-- {
			s.quarterMarxAB2ABInverse(groups[group])
		}
	}
}
