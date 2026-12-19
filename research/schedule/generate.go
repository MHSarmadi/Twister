// Package schedule contains the offline construction and verification logic for
// Twister's affine-plane quarter-round schedule. Production code uses the
// generated, hardcoded table in internal/schedule_tables.go instead.
package schedule

import "fmt"

const (
	FieldOrder     = 5
	LaneCount      = FieldOrder * FieldOrder
	RoundCount     = 4
	LayerCount     = 8
	GroupsPerLayer = 5
	LanesPerGroup  = 5
	Vertical       = 5 // Sentinel direction for x = constant.
	PackedLaneBits = 5
	PackedLaneMask = 1<<PackedLaneBits - 1
)

// LayerDirections follows the permutation order:
// Xi1, Sigma1, Gamma2, Lambda1, Xi2, Sigma2, Gamma1, Lambda2.
var layerDirections = [LayerCount]uint8{0, 3, 2, 1, Vertical, 3, 2, 4}

// DefaultAnchors are four distinct points on G_(Gamma2,1), the line
// y = 2x + 1 over GF(5). The fifth point (0x18) remains available when
// extending the construction to five outer rounds.
var defaultAnchors = [RoundCount]uint8{0x05, 0x10, 0x02, 0x0D}

// legacyLaneOrder preserves the original uploaded tuple's c,d,e ordering for
// each affine group. Groups here are ordered by canonical intercept t=0..4.
// This affects the exact permutation and is therefore part of the schedule,
// not merely presentation metadata.
var legacyLaneOrder = [LayerCount][GroupsPerLayer][LanesPerGroup]uint8{
	{
		{0x00, 0x01, 0x02, 0x03, 0x04}, {0x06, 0x08, 0x05, 0x07, 0x09},
		{0x0B, 0x0C, 0x0A, 0x0E, 0x0D}, {0x12, 0x13, 0x0F, 0x10, 0x11},
		{0x16, 0x18, 0x14, 0x15, 0x17},
	},
	{
		{0x00, 0x07, 0x0E, 0x10, 0x17}, {0x05, 0x0C, 0x03, 0x13, 0x15},
		{0x0A, 0x18, 0x01, 0x08, 0x11}, {0x06, 0x0F, 0x04, 0x0D, 0x16},
		{0x12, 0x14, 0x02, 0x09, 0x0B},
	},
	{
		{0x00, 0x08, 0x0B, 0x13, 0x16}, {0x05, 0x10, 0x02, 0x0D, 0x18},
		{0x07, 0x0A, 0x04, 0x12, 0x15}, {0x0F, 0x17, 0x01, 0x09, 0x0C},
		{0x0E, 0x14, 0x03, 0x06, 0x11},
	},
	{
		{0x00, 0x06, 0x0C, 0x12, 0x18}, {0x0B, 0x17, 0x04, 0x05, 0x11},
		{0x10, 0x16, 0x03, 0x09, 0x0A}, {0x08, 0x0E, 0x02, 0x0F, 0x15},
		{0x07, 0x13, 0x01, 0x0D, 0x14},
	},
	{
		{0x00, 0x05, 0x0A, 0x0F, 0x14}, {0x0B, 0x15, 0x01, 0x06, 0x10},
		{0x11, 0x16, 0x02, 0x07, 0x0C}, {0x08, 0x0D, 0x03, 0x12, 0x17},
		{0x09, 0x13, 0x04, 0x0E, 0x18},
	},
	{
		{0x00, 0x07, 0x0E, 0x10, 0x17}, {0x03, 0x15, 0x05, 0x0C, 0x13},
		{0x01, 0x11, 0x08, 0x0A, 0x18}, {0x04, 0x0D, 0x06, 0x0F, 0x16},
		{0x02, 0x09, 0x0B, 0x12, 0x14},
	},
	{
		{0x00, 0x08, 0x0B, 0x13, 0x16}, {0x02, 0x10, 0x05, 0x0D, 0x18},
		{0x04, 0x07, 0x0A, 0x12, 0x15}, {0x01, 0x17, 0x09, 0x0C, 0x0F},
		{0x03, 0x0E, 0x06, 0x11, 0x14},
	},
	{
		{0x00, 0x09, 0x0D, 0x11, 0x15}, {0x0E, 0x16, 0x01, 0x05, 0x12},
		{0x13, 0x17, 0x02, 0x06, 0x0A}, {0x07, 0x0B, 0x03, 0x0F, 0x18},
		{0x08, 0x10, 0x04, 0x0C, 0x14},
	},
}

type PackedGroup uint32
type Tables [RoundCount][LayerCount][GroupsPerLayer]PackedGroup

// DefaultAnchorSet returns a copy of the four production round anchors.
func DefaultAnchorSet() [RoundCount]uint8 { return defaultAnchors }

// Generate constructs the hardcoded production schedule from DefaultAnchors.
func Generate() (Tables, error) {
	return GenerateForAnchors(defaultAnchors)
}

// GenerateForAnchors constructs all outer-round tables. A layer A selects the
// affine groups belonging to the actual C and D layers at offsets +2 and +3
// in the cyclic layer chain. The round index wraps modulo RoundCount.
//
// For each group of A, the two selected C/D-line intersections are the a,b
// operands. If they coincide, the first other lane in that A-group's preserved
// legacy tuple order is used as the additional tenth a/b lane. Remaining lanes
// retain that same legacy order; a,b are stored in ascending lane order.
func GenerateForAnchors(anchors [RoundCount]uint8) (Tables, error) {
	var tables Tables

	for round := 0; round < RoundCount; round++ {
		if anchors[round] >= LaneCount {
			return tables, fmt.Errorf("anchor %d is outside the state: %d", round, anchors[round])
		}
	}

	for round := 0; round < RoundCount; round++ {
		for layer := 0; layer < LayerCount; layer++ {
			cRound, cLayer := sourcePosition(round, layer, 2)
			dRound, dLayer := sourcePosition(round, layer, 3)

			cLine := lineThrough(layerDirections[cLayer], anchors[cRound])
			dLine := lineThrough(layerDirections[dLayer], anchors[dRound])

			if layerDirections[cLayer] == layerDirections[dLayer] {
				return tables, fmt.Errorf("layer %d: C and D directions are parallel", layer)
			}

			for group := 0; group < GroupsPerLayer; group++ {
				currentLine := lineByIntercept(layerDirections[layer], group)
				cPoint, okC := intersectionPoint(currentLine, cLine)
				dPoint, okD := intersectionPoint(currentLine, dLine)
				if !okC || !okD {
					return tables, fmt.Errorf("round %d layer %d group %d: source line does not intersect current group", round, layer, group)
				}

				a, b := cPoint, dPoint
				if a == b {
					extra, ok := firstOtherLane(legacyLaneOrder[layer][group], a)
					if !ok {
						return tables, fmt.Errorf("round %d layer %d group %d: cannot choose extra a/b lane", round, layer, group)
					}
					if extra < a {
						a, b = extra, a
					} else {
						b = extra
					}
				} else if a > b {
					a, b = b, a
				}

				remaining := make([]uint8, 0, 3)
				for _, lane := range legacyLaneOrder[layer][group] {
					if lane != a && lane != b {
						remaining = append(remaining, lane)
					}
				}
				if len(remaining) != 3 {
					return tables, fmt.Errorf("round %d layer %d group %d: expected three remaining lanes, got %d", round, layer, group, len(remaining))
				}

				var tuple [LanesPerGroup]uint8
				tuple[0], tuple[1] = a, b
				copy(tuple[2:], remaining)
				tables[round][layer][group] = Pack(tuple)
			}
		}
	}

	if err := Validate(tables); err != nil {
		return Tables{}, err
	}
	return tables, nil
}

// Validate checks the hard structural properties required by the runtime.
func Validate(tables Tables) error {
	for round := 0; round < RoundCount; round++ {
		for layer := 0; layer < LayerCount; layer++ {
			var seen [LaneCount]bool
			for group := 0; group < GroupsPerLayer; group++ {
				if uint32(tables[round][layer][group])>>25 != 0 {
					return fmt.Errorf("round %d layer %d group %d: reserved packed bits are nonzero", round, layer, group)
				}
				tu := Unpack(tables[round][layer][group])
				for slot, lane := range tu {
					if lane >= LaneCount {
						return fmt.Errorf("round %d layer %d group %d slot %d: lane %d out of range", round, layer, group, slot, lane)
					}
					if seen[lane] {
						return fmt.Errorf("round %d layer %d: lane %02x occurs more than once", round, layer, lane)
					}
					seen[lane] = true
				}
			}
			for lane, ok := range seen {
				if !ok {
					return fmt.Errorf("round %d layer %d: lane %02x is missing", round, layer, lane)
				}
			}
		}
	}
	return nil
}

func sourcePosition(round, layer, offset int) (int, int) {
	layer += offset
	if layer >= LayerCount {
		return (round + 1) % RoundCount, layer - LayerCount
	}
	return round, layer
}

// Pack places lane i in bits [5*i, 5*i+4].
func Pack(lanes [LanesPerGroup]uint8) PackedGroup {
	var packed uint32
	for i, lane := range lanes {
		packed |= uint32(lane&PackedLaneMask) << (i * PackedLaneBits)
	}
	return PackedGroup(packed)
}

func Unpack(group PackedGroup) (lanes [LanesPerGroup]uint8) {
	v := uint32(group)
	for i := range lanes {
		lanes[i] = uint8((v >> (i * PackedLaneBits)) & PackedLaneMask)
	}
	return lanes
}

func lineThrough(direction, anchor uint8) [LanesPerGroup]uint8 {
	x, y := int(anchor)%FieldOrder, int(anchor)/FieldOrder
	intercept := x
	if direction != Vertical {
		intercept = mod5(y - int(direction)*x)
	}
	return lineByIntercept(direction, intercept)
}

func lineByIntercept(direction uint8, intercept int) (line [LanesPerGroup]uint8) {
	at := 0
	for lane := 0; lane < LaneCount; lane++ {
		x, y := lane%FieldOrder, lane/FieldOrder
		belongs := false
		if direction == Vertical {
			belongs = x == intercept
		} else {
			belongs = mod5(y-int(direction)*x) == intercept
		}
		if belongs {
			line[at] = uint8(lane)
			at++
		}
	}
	if at != LanesPerGroup {
		panic("schedule: affine line did not contain exactly five lanes")
	}
	return line
}

func intersectionPoint(a, b [LanesPerGroup]uint8) (uint8, bool) {
	var found uint8
	count := 0
	for _, x := range a {
		for _, y := range b {
			if x == y {
				found = x
				count++
			}
		}
	}
	return found, count == 1
}

func firstOtherLane(line [LanesPerGroup]uint8, excluded uint8) (uint8, bool) {
	for _, lane := range line {
		if lane != excluded {
			return lane, true
		}
	}
	return 0, false
}

func mod5(x int) int {
	x %= FieldOrder
	if x < 0 {
		x += FieldOrder
	}
	return x
}

// ValidateDefaultAnchors checks that all round anchors lie on the fixed
// Gamma2 group-1 bridge, y - 2x = 1 (mod 5).
func ValidateDefaultAnchors() error {
	var seen [LaneCount]bool
	for round, lane := range defaultAnchors {
		if seen[lane] {
			return fmt.Errorf("default anchor for round %d (%02x) is repeated", round, lane)
		}
		seen[lane] = true

		x, y := int(lane)%FieldOrder, int(lane)/FieldOrder
		if mod5(y-2*x) != 1 {
			return fmt.Errorf("default anchor for round %d (%02x) is not on Gamma2 group 1", round, lane)
		}
	}
	return nil
}
