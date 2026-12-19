package internal

// PackedGroup stores five lane indices in five-bit fields. Lane 0 occupies
// bits 0..4, lane 1 bits 5..9, and so on. The upper seven bits are unused.
type PackedGroup uint32

const (
	laneIndexBits = 5
	laneIndexMask = uint32(1<<laneIndexBits - 1)
)

// unpack returns lane indices in quarter-round operand order.
// This small function is intended to inline into quarterMarxAB2AB.
func (g PackedGroup) unpack() (i0, i1, i2, i3, i4 uint8) {
	v := uint32(g)
	i0 = uint8(v & laneIndexMask)
	v >>= laneIndexBits
	i1 = uint8(v & laneIndexMask)
	v >>= laneIndexBits
	i2 = uint8(v & laneIndexMask)
	v >>= laneIndexBits
	i3 = uint8(v & laneIndexMask)
	v >>= laneIndexBits
	i4 = uint8(v & laneIndexMask)
	return
}
