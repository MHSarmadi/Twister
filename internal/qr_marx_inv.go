package internal

import "math/bits"

// inv9 = 9^{-1} mod 2^64, computed once at init.
var inv9 = func() uint64 {
	x := uint64(1)
	for i := 0; i < 6; i++ {
		x *= 2 - 9*x // Newton iteration for mod-2^64 inverse; a must be odd
	}
	return x
}()

// prefixXor: inverse of x ↦ x ^ (x<<1) over GF(2)^64.
// Given S = m ^ (m<<1), returns m.
func prefixXor(x uint64) uint64 {
	x ^= x << 1
	x ^= x << 2
	x ^= x << 4
	x ^= x << 8
	x ^= x << 16
	x ^= x << 32
	return x
}

// Inverts one quarter_marx_ab2ab application (same index tuple i).
func (s *State1600) quarter_marx_ab2ab_inv(i [5]int) {
	var x, y, S, m, mprime uint64
	a, b, c, d, e := s.v[i[0]], s.v[i[1]], s.v[i[2]], s.v[i[3]], s.v[i[4]]

	// === Reverse post-mix (XOR, <<= 1) ===
	// Forward: m = a^b^c^d^e; m' = m<<1; out_i = m' ^ x_i
	// Sum:  S = 5m' ^ m = m' ^ m = (m<<1) ^ m
	// Recover m via prefix-XOR.
	S = a ^ b ^ c ^ d ^ e
	m = prefixXor(S)
	mprime = m << 1
	a ^= mprime
	b ^= mprime
	c ^= mprime
	d ^= mprime
	e ^= mprime

	// === Reverse mul chain (from last step to first) ===
	x, y = bits.Mul64(d, e)
	a ^= x
	b ^= y                       // undo (a,b) <- {d,e}
	e = bits.RotateLeft64(e, 32) // undo rotl(e)
	x, y = bits.Mul64(c, e)
	d ^= x
	a -= y                       // undo (d,a) <- {c,e}
	c = bits.RotateLeft64(c, 32) // undo rotl(c)
	x, y = bits.Mul64(a, c)
	b -= x
	e ^= y                       // undo (b,e) <- {a,c}
	d = bits.RotateLeft64(d, 32) // undo rotl(d)
	x, y = bits.Mul64(b, d)
	e -= x
	c ^= y // undo (e,c) <- {b,d}
	a = bits.RotateLeft64(a, 32)
	b = bits.RotateLeft64(b, 32) // undo rotl(a,b)
	x, y = bits.Mul64(a, b)
	c -= x
	d -= y // undo (c,d) <- {a,b}

	// === Reverse pre-mix (ADD, <<= 1) ===
	// Forward: m = a+b+c+d+e; m' = 2m; out_i = m' - x_i
	// Sum:  S = 5·2m - m = 9m
	// Recover m via modular inverse of 9.
	S = a + b + c + d + e
	m = S * inv9
	mprime = m << 1
	a = mprime - a
	b = mprime - b
	c = mprime - c
	d = mprime - d
	e = mprime - e

	// === Reverse constant injection ===
	a ^= c0
	b ^= c1

	s.v[i[0]], s.v[i[1]], s.v[i[2]], s.v[i[3]], s.v[i[4]] = a, b, c, d, e
}
