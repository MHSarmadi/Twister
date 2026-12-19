package internal

import "math/bits"

// inv9 is 9^(-1) modulo 2^64. Since 9 is odd, this inverse exists.
// 9 * 0x8e38e38e38e38e39 == 1 (mod 2^64).
const inv9 uint64 = 0x8e38e38e38e38e39

// inversePrefixXOR is the inverse of x -> x ^ (x << 1) over GF(2)^64.
// The unrolled shifts are faster than a loop and are independent of data.
func inversePrefixXOR(x uint64) uint64 {
	x ^= x << 1
	x ^= x << 2
	x ^= x << 4
	x ^= x << 8
	x ^= x << 16
	x ^= x << 32
	return x
}

// quarterMarxAB2ABInverse exactly reverses quarterMarxAB2AB for the same
// packed tuple. All arithmetic is modulo 2^64.
func (s *State1600) quarterMarxAB2ABInverse(group PackedGroup) {
	var x, y uint64
	var m uint64
	
	i0, i1, i2, i3, i4 := group.unpack()
	a, b, c, d, e := s.v[i0], s.v[i1], s.v[i2], s.v[i3], s.v[i4]

	// Undo post-round XOR mixing. The XOR of the five output words is
	// m ^ (m << 1), which is inverted by inversePrefixXOR.
	m = inversePrefixXOR(a ^ b ^ c ^ d ^ e)
	m <<= 1
	a ^= m
	b ^= m
	c ^= m
	d ^= m
	e ^= m

	// Reverse the multiplication / rotation chain.
	x, y = bits.Mul64(d, e)
	a ^= x
	b ^= y
	e = bits.RotateLeft64(e, 32)

	x, y = bits.Mul64(c, e)
	d ^= x
	a -= y
	c = bits.RotateLeft64(c, 32)

	x, y = bits.Mul64(a, c)
	b -= x
	e ^= y
	d = bits.RotateLeft64(d, 32)

	x, y = bits.Mul64(b, d)
	e -= x
	c ^= y
	a, b = bits.RotateLeft64(a, 32), bits.RotateLeft64(b, 32)

	x, y = bits.Mul64(a, b)
	c -= x
	d -= y

	// Undo pre-round additive mixing. If S is the sum of the five mixed
	// outputs and T is the original sum, S = 9*T (mod 2^64).
	m = (a + b + c + d + e) * inv9
	m <<= 1
	a, b, c, d, e = m-a, m-b, m-c, m-d, m-e

	// XOR domain-separation constants are self-inverse.
	a ^= qrConstantA
	b ^= qrConstantB

	s.v[i0], s.v[i1], s.v[i2], s.v[i3], s.v[i4] = a, b, c, d, e
}
