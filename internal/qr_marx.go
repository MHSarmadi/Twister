package internal

import "math/bits"

func (s *State1600) quarter_marx_ab2ab(i [5]int) {
	var x, y uint64
	a, b, c, d, e := s.v[i[0]], s.v[i[1]], s.v[i[2]], s.v[i[3]], s.v[i[4]]

	// Injecting "Twister! Sarmadi"
	a ^= c0
	b ^= c1

	// Pre-round m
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

	// Post-round mixture
	m = a ^ b ^ c ^ d ^ e
	m <<= 1
	a, b, c, d, e = m^a, m^b, m^c, m^d, m^e

	s.v[i[0]], s.v[i[1]], s.v[i[2]], s.v[i[3]], s.v[i[4]] = a, b, c, d, e
}

// "Twister! Sarmadi"
const c0, c1 uint64 = 0x5477697374657221, 0x205361726d616469
