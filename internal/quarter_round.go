package internal

import "math/bits"

// quarterMarxAB2AB applies one MACE-like Marx quarter-round to five distinct
// state lanes. The packed tuple is decoded once; no schedule work or memory
// allocation occurs in this hot path.
func (s *State1600) quarterMarxAB2AB(group PackedGroup) {
	var x, y uint64
	
	i0, i1, i2, i3, i4 := group.unpack()
	a, b, c, d, e := s.v[i0], s.v[i1], s.v[i2], s.v[i3], s.v[i4]

	// Domain separation / fixed quarter-round constants.
	a ^= qrConstantA
	b ^= qrConstantB

	// Pre-round additive mixing: (2*sum(x) - x_i) mod 2^64.
	m := a + b + c + d + e
	m <<= 1
	a, b, c, d, e = m-a, m-b, m-c, m-d, m-e

	// (c, d) <- {a, b}
	x, y = bits.Mul64(a, b)
	c += x
	d += y
	a, b = bits.RotateLeft64(a, 32), bits.RotateLeft64(b, 32)

	// (e, c) <- {b, d}
	x, y = bits.Mul64(b, d)
	e += x
	c ^= y
	d = bits.RotateLeft64(d, 32)

	// (b, e) <- {a, c}
	x, y = bits.Mul64(a, c)
	b += x
	e ^= y
	c = bits.RotateLeft64(c, 32)

	// (d, a) <- {c, e}
	x, y = bits.Mul64(c, e)
	d ^= x
	a += y
	e = bits.RotateLeft64(e, 32)

	// (a, b) <- {d, e}
	x, y = bits.Mul64(d, e)
	a ^= x
	b ^= y

	// Post-round XOR mixing: x_i <- x_i ^ (sum(x) << 1).
	m = a ^ b ^ c ^ d ^ e
	m <<= 1
	a, b, c, d, e = m^a, m^b, m^c, m^d, m^e

	s.v[i0], s.v[i1], s.v[i2], s.v[i3], s.v[i4] = a, b, c, d, e
}
