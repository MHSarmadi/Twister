package schedule

import "testing"

func TestThreeCrossRoundCDAssignments(t *testing.T) {
	cases := []struct {
		name                 string
		round, layer, offset int
		wantRound, wantLayer int
	}{
		{"Sigma2_C", 0, 5, 2, 0, 7},
		{"Sigma2_D", 0, 5, 3, 1, 0},
		{"Gamma1_C", 0, 6, 2, 1, 0},
		{"Gamma1_D", 0, 6, 3, 1, 1},
		{"Lambda2_C", 0, 7, 2, 1, 1},
		{"Lambda2_D", 0, 7, 3, 1, 2},
		{"wrap_Sigma2_D", 3, 5, 3, 0, 0},
		{"wrap_Gamma1_C", 3, 6, 2, 0, 0},
		{"wrap_Lambda2_D", 3, 7, 3, 0, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotRound, gotLayer := sourcePosition(tc.round, tc.layer, tc.offset)
			if gotRound != tc.wantRound || gotLayer != tc.wantLayer {
				t.Fatalf("sourcePosition(%d,%d,+%d)=(%d,%d), want (%d,%d)",
					tc.round, tc.layer, tc.offset, gotRound, gotLayer, tc.wantRound, tc.wantLayer)
			}
		})
	}
}

func TestDefaultAnchorsRemainOnGamma2Bridge(t *testing.T) {
	if err := ValidateDefaultAnchors(); err != nil {
		t.Fatal(err)
	}
	bridge := lineByIntercept(2, 1)
	for round, anchor := range defaultAnchors {
		found := false
		for _, lane := range bridge {
			found = found || lane == anchor
		}
		if !found {
			t.Fatalf("round %d anchor %02x is not on Gamma2 group 1: %v", round, anchor, bridge)
		}
	}
}

func TestLegacyLaneOrderMatchesAffineGroups(t *testing.T) {
	for layer := 0; layer < LayerCount; layer++ {
		for group := 0; group < GroupsPerLayer; group++ {
			want := lineByIntercept(layerDirections[layer], group)
			got := legacyLaneOrder[layer][group]
			seen := [LaneCount]bool{}
			for _, lane := range got {
				if seen[lane] {
					t.Fatalf("layer %d group %d repeats lane %02x", layer, group, lane)
				}
				seen[lane] = true
			}
			for _, lane := range want {
				if !seen[lane] {
					t.Fatalf("layer %d group %d legacy order misses affine lane %02x", layer, group, lane)
				}
			}
		}
	}
}

func TestGeneratedSchedulePartitionsEveryLayer(t *testing.T) {
	tables, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(tables); err != nil {
		t.Fatal(err)
	}
}

func TestOriginAnchorsReproduceLegacyTuples(t *testing.T) {
	// The original uploaded layer schedules used the origin as the common
	// intersection. Their exact tuples are retained here as a regression
	// fixture; quarter-round groups may appear in a different group order.
	legacy := [LayerCount][GroupsPerLayer][LanesPerGroup]uint8{
		{
			{0x00, 0x01, 0x02, 0x03, 0x04}, {0x06, 0x08, 0x05, 0x07, 0x09},
			{0x0B, 0x0C, 0x0A, 0x0E, 0x0D}, {0x12, 0x13, 0x0F, 0x10, 0x11},
			{0x16, 0x18, 0x14, 0x15, 0x17},
		},
		{
			{0x00, 0x07, 0x0E, 0x10, 0x17}, {0x0A, 0x18, 0x01, 0x08, 0x11},
			{0x12, 0x14, 0x02, 0x09, 0x0B}, {0x05, 0x0C, 0x03, 0x13, 0x15},
			{0x06, 0x0F, 0x04, 0x0D, 0x16},
		},
		{
			{0x00, 0x08, 0x0B, 0x13, 0x16}, {0x0F, 0x17, 0x01, 0x09, 0x0C},
			{0x05, 0x10, 0x02, 0x0D, 0x18}, {0x0E, 0x14, 0x03, 0x06, 0x11},
			{0x07, 0x0A, 0x04, 0x12, 0x15},
		},
		{
			{0x00, 0x06, 0x0C, 0x12, 0x18}, {0x07, 0x13, 0x01, 0x0D, 0x14},
			{0x08, 0x0E, 0x02, 0x0F, 0x15}, {0x10, 0x16, 0x03, 0x09, 0x0A},
			{0x0B, 0x17, 0x04, 0x05, 0x11},
		},
		{
			{0x00, 0x05, 0x0A, 0x0F, 0x14}, {0x0B, 0x15, 0x01, 0x06, 0x10},
			{0x11, 0x16, 0x02, 0x07, 0x0C}, {0x08, 0x0D, 0x03, 0x12, 0x17},
			{0x09, 0x13, 0x04, 0x0E, 0x18},
		},
		{
			{0x00, 0x07, 0x0E, 0x10, 0x17}, {0x01, 0x11, 0x08, 0x0A, 0x18},
			{0x02, 0x09, 0x0B, 0x12, 0x14}, {0x03, 0x15, 0x05, 0x0C, 0x13},
			{0x04, 0x0D, 0x06, 0x0F, 0x16},
		},
		{
			{0x00, 0x08, 0x0B, 0x13, 0x16}, {0x01, 0x17, 0x09, 0x0C, 0x0F},
			{0x02, 0x10, 0x05, 0x0D, 0x18}, {0x03, 0x0E, 0x06, 0x11, 0x14},
			{0x04, 0x07, 0x0A, 0x12, 0x15},
		},
		{
			{0x00, 0x09, 0x0D, 0x11, 0x15}, {0x0E, 0x16, 0x01, 0x05, 0x12},
			{0x13, 0x17, 0x02, 0x06, 0x0A}, {0x07, 0x0B, 0x03, 0x0F, 0x18},
			{0x08, 0x10, 0x04, 0x0C, 0x14},
		},
	}

	var zeroAnchors [RoundCount]uint8
	generated, err := GenerateForAnchors(zeroAnchors)
	if err != nil {
		t.Fatal(err)
	}

	for layer := 0; layer < LayerCount; layer++ {
		for group := 0; group < GroupsPerLayer; group++ {
			got := Unpack(generated[0][layer][group])
			found := false
			for _, want := range legacy[layer] {
				if got == want {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("layer %d: generated tuple %v has no exact legacy match", layer, got)
			}
		}
	}
}

func TestRoundTransitionSupportsKeepFiveLaneBridge(t *testing.T) {
	tables, err := Generate()
	if err != nil {
		t.Fatal(err)
	}

	for round := 0; round < RoundCount; round++ {
		next := (round + 1) % RoundCount
		checks := []struct {
			leftLayer  int
			rightLayer int
			bridge     [LanesPerGroup]uint8
		}{
			{5, 6, lineThrough(layerDirections[0], defaultAnchors[next])}, // Sigma2 -> Gamma1, common Xi1(next)
			{6, 7, lineThrough(layerDirections[1], defaultAnchors[next])}, // Gamma1 -> Lambda2, common Sigma1(next)
			{7, 0, lineThrough(layerDirections[2], defaultAnchors[next])}, // Lambda2 -> Xi1(next), common Gamma2(next)
		}
		for _, check := range checks {
			left := abSupport(tables[round][check.leftLayer])
			rightRound := round
			if check.leftLayer == 7 {
				rightRound = next
			}
			right := abSupport(tables[rightRound][check.rightLayer])
			for _, lane := range check.bridge {
				if !left[lane] || !right[lane] {
					t.Errorf("round %d transition %d->%d misses bridge lane %02x", round, check.leftLayer, check.rightLayer, lane)
				}
			}
		}
	}
}

func abSupport(groups [GroupsPerLayer]PackedGroup) [LaneCount]bool {
	var support [LaneCount]bool
	for _, packed := range groups {
		lanes := Unpack(packed)
		support[lanes[0]] = true
		support[lanes[1]] = true
	}
	return support
}

func TestAdjacentGeometricSupportsHaveExpectedOverlap(t *testing.T) {
	for round := 0; round < RoundCount; round++ {
		for layer := 0; layer < LayerCount; layer++ {
			nextRound, nextLayer := round, layer+1
			if nextLayer == LayerCount {
				nextLayer = 0
				nextRound = (round + 1) % RoundCount
			}

			left := geometricSupport(round, layer)
			right := geometricSupport(nextRound, nextLayer)
			overlap := 0
			for lane := 0; lane < LaneCount; lane++ {
				if left[lane] && right[lane] {
					overlap++
				}
			}

			// Xi2 -> Sigma2 and Sigma2 -> Gamma1 are the two mixed-anchor
			// adjacencies. Their non-bridge source lines cross outside the
			// shared bridge, adding one geometric lane to the overlap.
			want := 5
			if layer == 4 || layer == 5 {
				want = 6
			}
			if overlap != want {
				t.Fatalf("round %d transition layer %d->%d: geometric support overlap=%d, want %d", round, layer, nextLayer, overlap, want)
			}
		}
	}
}

func geometricSupport(round, layer int) [LaneCount]bool {
	cRound, cLayer := sourcePosition(round, layer, 2)
	dRound, dLayer := sourcePosition(round, layer, 3)
	cLine := lineThrough(layerDirections[cLayer], defaultAnchors[cRound])
	dLine := lineThrough(layerDirections[dLayer], defaultAnchors[dRound])
	var support [LaneCount]bool
	for _, lane := range cLine {
		support[lane] = true
	}
	for _, lane := range dLine {
		support[lane] = true
	}
	return support
}

func TestFourConsecutiveDirectionsAreDistinct(t *testing.T) {
	for start := 0; start < LayerCount; start++ {
		var seen [Vertical + 1]bool
		for offset := 0; offset < 4; offset++ {
			direction := layerDirections[(start+offset)%LayerCount]
			if seen[direction] {
				t.Fatalf("four-layer window starting at %d repeats direction %d", start, direction)
			}
			seen[direction] = true
		}
	}
}

func TestEveryLayerUsesItsTrueCDLinesAndOneExtraABLane(t *testing.T) {
	tables, err := Generate()
	if err != nil {
		t.Fatal(err)
	}

	for round := 0; round < RoundCount; round++ {
		for layer := 0; layer < LayerCount; layer++ {
			cRound, cLayer := sourcePosition(round, layer, 2)
			dRound, dLayer := sourcePosition(round, layer, 3)
			cLine := lineThrough(layerDirections[cLayer], defaultAnchors[cRound])
			dLine := lineThrough(layerDirections[dLayer], defaultAnchors[dRound])
			intersection, ok := intersectionPoint(cLine, dLine)
			if !ok {
				t.Fatalf("round %d layer %d: C/D lines do not meet at one point", round, layer)
			}

			var required [LaneCount]bool
			requiredCount := 0
			for _, lane := range cLine {
				required[lane] = true
			}
			for _, lane := range dLine {
				required[lane] = true
			}
			for _, selected := range required {
				if selected {
					requiredCount++
				}
			}
			if requiredCount != 9 {
				t.Fatalf("round %d layer %d: C/D union has %d lanes, want 9", round, layer, requiredCount)
			}

			selected := abSupport(tables[round][layer])
			selectedCount, extras := 0, make([]uint8, 0, 1)
			for lane, included := range selected {
				if included {
					selectedCount++
					if !required[lane] {
						extras = append(extras, uint8(lane))
					}
				}
			}
			if selectedCount != 10 || len(extras) != 1 {
				t.Fatalf("round %d layer %d: selected %d AB lanes with %d extras, want 10 and 1", round, layer, selectedCount, len(extras))
			}

			intersectionGroup := lineThrough(layerDirections[layer], intersection)
			extraInGroup := false
			for _, lane := range intersectionGroup {
				extraInGroup = extraInGroup || lane == extras[0]
			}
			if !extraInGroup {
				t.Fatalf("round %d layer %d: extra AB lane %02x is outside the group containing intersection %02x", round, layer, extras[0], intersection)
			}
		}
	}
}
