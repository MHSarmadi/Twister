package internal

const (
	outerRounds    = 4
	layerCount     = 8
	groupsPerLayer = 5
	stateLanes     = 25
)

// Per-quarter-round domain constants. These are deliberately independent of
// the outer-round injection constants in permutation.go.
const (
	qrConstantA uint64 = 0x5477697374657221 // "Twister!"
	qrConstantB uint64 = 0x205361726d616469 // " Sarmadi"
)
