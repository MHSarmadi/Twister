package internal

import (
	"math/rand"
	"testing"

	"github.com/MHSarmadi/Twister/research/schedule"
)

func TestPackedGroupRoundTrip(t *testing.T) {
	want := [5]uint8{0, 1, 2, 3, 4}
	u0, u1, u2, u3, u4 := (PackedGroup)(0x00418820).unpack()
	got := [5]uint8{u0, u1, u2, u3, u4}
	if got != want {
		t.Fatalf("unpack: got %v, want %v", got, want)
	}
}

func TestQuarterRoundInverse(t *testing.T) {
	rng := rand.New(rand.NewSource(0x74776973746572))
	for trial := 0; trial < 2000; trial++ {
		var state State1600
		for lane := range state.v {
			state.v[lane] = rng.Uint64()
		}
		want := state
		group := roundTables[trial%outerRounds][(trial/outerRounds)%layerCount][(trial/layerCount)%groupsPerLayer]

		state.quarterMarxAB2AB(group)
		state.quarterMarxAB2ABInverse(group)

		if state != want {
			t.Fatalf("trial %d: quarter-round inverse did not restore the state", trial)
		}
	}
}

func TestPermutationInverse(t *testing.T) {
	rng := rand.New(rand.NewSource(0x756d627261))
	for _, rounds := range []int{0, 1, 2, 4, 5, 8, 13} {
		for trial := 0; trial < 24; trial++ {
			var state State1600
			for lane := range state.v {
				state.v[lane] = rng.Uint64()
			}
			want := state

			state.Permute(rounds)
			state.PermuteInverse(rounds)
			if state != want {
				t.Fatalf("rounds=%d trial=%d: inverse did not restore the state", rounds, trial)
			}
		}
	}
}

func TestNegativeRoundCountIsNoop(t *testing.T) {
	var state State1600
	for lane := range state.v {
		state.v[lane] = uint64(lane+1) * 0x9E3779B97F4A7C15
	}
	want := state
	state.Permute(-1)
	state.PermuteInverse(-1)
	if state != want {
		t.Fatal("negative round counts must be no-ops")
	}
}

func TestHardcodedScheduleMatchesGenerator(t *testing.T) {
	generated, err := schedule.Generate()
	if err != nil {
		t.Fatal(err)
	}
	for round := 0; round < outerRounds; round++ {
		for layer := 0; layer < layerCount; layer++ {
			for group := 0; group < groupsPerLayer; group++ {
				got := uint32(roundTables[round][layer][group])
				want := uint32(generated[round][layer][group])
				if got != want {
					t.Fatalf("table mismatch at round=%d layer=%d group=%d: %08x != %08x", round, layer, group, got, want)
				}
			}
		}
	}
}

func TestHardcodedSchedulePartitionsState(t *testing.T) {
	for round := 0; round < outerRounds; round++ {
		for layer := 0; layer < layerCount; layer++ {
			var seen [stateLanes]bool
			for group := 0; group < groupsPerLayer; group++ {
				u0, u1, u2, u3, u4 := roundTables[round][layer][group].unpack()
				indices := [5]uint8{u0, u1, u2, u3, u4}
				for _, lane := range indices {
					if lane >= stateLanes {
						t.Fatalf("round=%d layer=%d has out-of-range lane %d", round, layer, lane)
					}
					if seen[lane] {
						t.Fatalf("round=%d layer=%d repeats lane %02x", round, layer, lane)
					}
					seen[lane] = true
				}
			}
			for lane, ok := range seen {
				if !ok {
					t.Fatalf("round=%d layer=%d misses lane %02x", round, layer, lane)
				}
			}
		}
	}
}

func TestInverseConstant(t *testing.T) {
	nine := uint64(9)
	product := nine * inv9
	if product != 1 {
		t.Fatalf("inv9 is incorrect: 9 * %016x = %016x", inv9, product)
	}
}

func TestInversePrefixXOR(t *testing.T) {
	rng := rand.New(rand.NewSource(0x707265666978))
	for i := 0; i < 10000; i++ {
		want := rng.Uint64()
		encoded := want ^ (want << 1)
		if got := inversePrefixXOR(encoded); got != want {
			t.Fatalf("trial %d: got %016x, want %016x", i, got, want)
		}
	}
}

var benchmarkSink uint64

func BenchmarkQuarterRound(b *testing.B) {
	var state State1600
	group := roundTables[0][0][0]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.quarterMarxAB2AB(group)
	}
	b.StopTimer()
	for _, word := range state.v {
		benchmarkSink ^= word
	}
}

func BenchmarkPermuteFourRounds(b *testing.B) {
	var state State1600
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.Permute(outerRounds)
	}
	b.StopTimer()
	for _, word := range state.v {
		benchmarkSink ^= word
	}
}

func BenchmarkPermuteInverseFourRounds(b *testing.B) {
	var state State1600
	state.Permute(outerRounds)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.PermuteInverse(outerRounds)
	}
	b.StopTimer()
	for _, word := range state.v {
		benchmarkSink ^= word
	}
}
