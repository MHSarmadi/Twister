package twister

import (
	"testing"
)

func TestPublicPermuteInverse(t *testing.T) {
	var state Twister
	for lane := 0; lane < 25; lane++ {
		state.Inject(uint64(lane+1)*0x9E3779B97F4A7C15, lane)
	}
	want := state

	state.Permute()
	state.PermuteInverse()

	if state != want {
		t.Fatal("public PermuteInverse did not restore the pre-Permute state")
	}
}

func TestNewTwister320BitSeedKnownAnswer(t *testing.T) {
	seed := [5]uint64{
		0x0123456789abcdef,
		0xfedcba9876543210,
		0x0f1e2d3c4b5a6978,
		0x8877665544332211,
		0xdeadbeefcafebabe,
	}
	want := [25]uint64{
		0x6e0e978623d075b1, 0x31adeb977ed5a14c, 0x8ba972f4ec08655b,
		0x13175304da6a33f0, 0xf074bec80105ce5e, 0x5988a18e4170dee7,
		0x36b1256ddaac94ca, 0x84098058b336548e, 0xf89a6b4ab5dfcb5d,
		0x9b6a251f9bb2cca0, 0xfe20162951162758, 0xb3665af453519783,
		0x5cc5df527d67909d, 0x769ac8daca7c3a10, 0x7d779083cc8659fa,
		0xe5199dd5fb3ff40c, 0x1643f4e606a3dc45, 0x1c932e1032a18cb7,
		0x4aa0729835a6a62f, 0xaa50b6e74f701052, 0x2115d7a8a9fd946d,
		0xc386e8d73e318670, 0x004acea204a35ae9, 0x7712cd08206ce93e,
		0xe598d6fa73073c5d,
	}

	state := NewTwister_320bitSeed(seed)
	defer state.Wipe()
	for lane, expected := range want {
		if got := state.Read(lane); got != expected {
			t.Fatalf("lane %02x: got %016x, want %016x", lane, got, expected)
		}
	}
}

func TestReadInjectBounds(t *testing.T) {
	var state Twister
	for _, lane := range []int{-1, 25} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Read(%d) did not panic", lane)
				}
			}()
			state.Read(lane)
		}()
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Inject(..., %d) did not panic", lane)
				}
			}()
			state.Inject(1, lane)
		}()
	}
}
