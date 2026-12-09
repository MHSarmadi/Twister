package internal

import (
	"math/rand"
	"testing"
)

func TestQRInvertible(t *testing.T) {
	r := rand.New(rand.NewSource(0))
	idx := [5]int{0x00, 0x06, 0x0B, 0x12, 0x16}
	for trial := 0; trial < 500; trial++ {
		s := &State1600{}
		for i := range s.v {
			s.v[i] = r.Uint64()
		}
		want := *s
		s.quarter_marx_ab2ab(idx)
		s.quarter_marx_ab2ab_inv(idx)
		for i := range s.v {
			if s.v[i] != want.v[i] {
				t.Fatalf("trial %d: state[%d] mismatch: %x != %x", trial, i, s.v[i], want.v[i])
			}
		}
	}
}
