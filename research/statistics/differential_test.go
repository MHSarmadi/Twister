// Package statistics contains reproducible, non-cryptographic smoke tests for
// diffusion and output balance. Passing these tests is not a security proof.
package statistics

import (
	"math/bits"
	"math/rand"
	"testing"

	"github.com/MHSarmadi/Twister/internal"
)

func randomState(rng *rand.Rand) (state internal.State1600) {
	for lane := 0; lane < 25; lane++ {
		state.Inject(rng.Uint64(), lane)
	}
	return
}

func xorLane(state *internal.State1600, lane int, mask uint64) {
	old := state.Read(lane)
	state.Inject((old^mask)-old, lane)
}

func stateHammingDistance(a, b *internal.State1600) int {
	distance := 0
	for lane := 0; lane < 25; lane++ {
		distance += bits.OnesCount64(a.Read(lane) ^ b.Read(lane))
	}
	return distance
}

func TestPermutationAvalanche(t *testing.T) {
	rng := rand.New(rand.NewSource(0x4156414c414e4348))
	const samples = 160
	totalDistance := 0
	minimum, maximum := 1600, 0

	for sample := 0; sample < samples; sample++ {
		base := randomState(rng)
		changed := base
		lane := rng.Intn(25)
		bit := uint(rng.Intn(64))
		xorLane(&changed, lane, uint64(1)<<bit)

		base.Permute(4)
		changed.Permute(4)
		distance := stateHammingDistance(&base, &changed)
		totalDistance += distance
		if distance < minimum {
			minimum = distance
		}
		if distance > maximum {
			maximum = distance
		}
	}

	average := float64(totalDistance) / samples
	t.Logf("4-round avalanche: samples=%d average=%.2f/1600 min=%d max=%d", samples, average, minimum, maximum)
	if average < 680 || average > 920 {
		t.Fatalf("average avalanche distance %.2f is outside the broad smoke-test interval [680,920]", average)
	}
}

func TestOutputBitBalance(t *testing.T) {
	rng := rand.New(rand.NewSource(0x42495442414c414e))
	const samples = 256
	var ones uint64
	const totalBits = samples * 1600

	for sample := 0; sample < samples; sample++ {
		state := randomState(rng)
		state.Permute(4)
		for lane := 0; lane < 25; lane++ {
			ones += uint64(bits.OnesCount64(state.Read(lane)))
		}
	}

	fraction := float64(ones) / totalBits
	t.Logf("4-round output bit balance: samples=%d one_fraction=%.5f", samples, fraction)
	if fraction < 0.47 || fraction > 0.53 {
		t.Fatalf("global output bit fraction %.5f is outside [0.47,0.53]", fraction)
	}
}

func TestFixedDifferentialOutputProfile(t *testing.T) {
	rng := rand.New(rand.NewSource(0x444946464552454e))
	const samples = 192
	const inputLane = 7
	const inputBit = 29
	totalDistance := 0
	var flipCounts [25][64]int

	for sample := 0; sample < samples; sample++ {
		base := randomState(rng)
		changed := base
		xorLane(&changed, inputLane, uint64(1)<<inputBit)
		base.Permute(4)
		changed.Permute(4)

		for lane := 0; lane < 25; lane++ {
			delta := base.Read(lane) ^ changed.Read(lane)
			totalDistance += bits.OnesCount64(delta)
			for bit := 0; bit < 64; bit++ {
				flipCounts[lane][bit] += int((delta >> bit) & 1)
			}
		}
	}

	average := float64(totalDistance) / samples
	minRate, maxRate := 1.0, 0.0
	for lane := 0; lane < 25; lane++ {
		for bit := 0; bit < 64; bit++ {
			rate := float64(flipCounts[lane][bit]) / samples
			if rate < minRate {
				minRate = rate
			}
			if rate > maxRate {
				maxRate = rate
			}
		}
	}

	t.Logf("fixed differential (lane=%d bit=%d): average=%.2f/1600 per-output-bit-flip-rate=[%.3f,%.3f]", inputLane, inputBit, average, minRate, maxRate)
	if average < 680 || average > 920 {
		t.Fatalf("fixed differential average %.2f is outside [680,920]", average)
	}
	if minRate < 0.25 || maxRate > 0.75 {
		t.Fatalf("per-output-bit flip rates are unusually concentrated: [%.3f, %.3f]", minRate, maxRate)
	}
}

func TestFullSingleBitDifferentialSweep(t *testing.T) {
	rng := rand.New(rand.NewSource(0x46554c4c53574545))
	var distanceByLane [25]int
	totalDistance := 0
	minimum, maximum := 1600, 0

	// Exercise every one of the 1,600 possible one-bit input XOR differences
	// once, each against an independent random base state.
	for lane := 0; lane < 25; lane++ {
		for bit := uint(0); bit < 64; bit++ {
			base := randomState(rng)
			changed := base
			xorLane(&changed, lane, uint64(1)<<bit)
			base.Permute(4)
			changed.Permute(4)

			distance := stateHammingDistance(&base, &changed)
			distanceByLane[lane] += distance
			totalDistance += distance
			if distance < minimum {
				minimum = distance
			}
			if distance > maximum {
				maximum = distance
			}
		}
	}

	average := float64(totalDistance) / 1600
	minimumLaneAverage, maximumLaneAverage := 1600.0, 0.0
	for _, total := range distanceByLane {
		laneAverage := float64(total) / 64
		if laneAverage < minimumLaneAverage {
			minimumLaneAverage = laneAverage
		}
		if laneAverage > maximumLaneAverage {
			maximumLaneAverage = laneAverage
		}
	}

	t.Logf("all 1,600 one-bit input deltas: mean=%.2f/1600 individual=[%d,%d] per-input-lane-means=[%.2f,%.2f]", average, minimum, maximum, minimumLaneAverage, maximumLaneAverage)
	if average < 680 || average > 920 {
		t.Fatalf("mean single-bit differential distance %.2f is outside [680,920]", average)
	}
	if minimumLaneAverage < 680 || maximumLaneAverage > 920 {
		t.Fatalf("per-lane mean differential distance [%.2f, %.2f] is outside [680,920]", minimumLaneAverage, maximumLaneAverage)
	}
}
