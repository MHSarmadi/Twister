# Twister research notes and verification tools

This directory contains the offline construction and lightweight empirical
checks for the current schedule. Production execution does **not** import this
code; it uses the generated constants in `internal/schedule_tables.go`.

## 1. Affine geometry

Lanes are the points of `GF(5)^2`, with the existing mapping

$$
(x,y)=(i\bmod 5,\lfloor i/5\rfloor),\quad 0\le i<25.
$$

The eight directions, in execution order, are

$$
(0,3,2,1,\infty,3,2,4).
$$

For finite slope \(m\), a group is the line

$$
G_{m,t}=\{(x,y):y=mx+t\pmod 5\},
$$

and for the vertical direction it is \(x=t\). Every layer's five groups
partition the 25 lanes. Every four consecutive directions are distinct,
including windows crossing the eight-layer boundary.

## 2. Round anchors and the actual C/D chain

The round anchors are the four lane indices

```text
round 0: 0x05 = (0,1)
round 1: 0x10 = (1,3)
round 2: 0x02 = (2,0)
round 3: 0x0d = (3,2)
```

They lie on the fixed bridge line `Gamma2 group 1`, namely

$$
y-2x=1\pmod 5.
$$

The fifth point on that line is `0x18`; it is left unused in the four-round
schedule. The anchor changes each outer round, while the `Gamma2` bridge group
remains the same. The schedule is cyclic across the four configured outer
rounds, so the final round's `+1` source references round zero.

For a layer \(A\), the source groups are the groups in its actual next-next
and next-next-next layers, \(C\) and \(D\):

$$
S_A^{(r)}=G_C^{(r_C)}\cup G_D^{(r_D)}.
$$

The source round indices are advanced when the layer chain crosses the
`Lambda2 -> Xi1` boundary. This directly encodes the transition assignments:

$$
\begin{aligned}
S_{\Sigma_2}^{(r)}&=G_{\Lambda_2}^{(r)}\cup G_{\Xi_1}^{(r+1)},\\
S_{\Gamma_1}^{(r)}&=G_{\Xi_1}^{(r+1)}\cup G_{\Sigma_1}^{(r+1)},\\
S_{\Lambda_2}^{(r)}&=G_{\Sigma_1}^{(r+1)}\cup G_{\Gamma_2}^{(r+1)}.
\end{aligned}
$$

All round superscripts wrap modulo four.

## 3. From nine geometric lanes to ten a/b operands

Two source lines have different directions and meet at exactly one lane. Their
union therefore contains nine distinct lanes. Every group of the current
layer intersects each source line exactly once. In the group containing the
source-line intersection, those two incidences coincide, so one additional
lane from that same group is selected. This yields ten distinct `a,b` lanes:
two in each of the current layer's five groups.

The extra lane is chosen as the first available lane in that group's preserved
legacy tuple order. The `a,b` operands are stored in ascending lane-index
order. The remaining `c,d,e` operands retain the original tuple's lane order.
This deliberately preserves the old schedule's within-group ordering when all
anchors are set to the origin; `TestOriginAnchorsReproduceLegacyTuples` checks
that regression case against the uploaded implementation.

The nine-lane geometric union and the ten-lane `a,b` selection are distinct
objects. Adjacent supports always share their complete five-lane bridge. Two
adjacencies have one additional geometric intersection outside that bridge:

- `Xi2(r) -> Sigma2(r)`: the non-bridge lines are `Gamma1(r)` and
  `Xi1(r+1)`; their intersection lies outside the shared `Lambda2(r)` line.
- `Sigma2(r) -> Gamma1(r)`: the non-bridge lines are `Lambda2(r)` and
  `Sigma1(r+1)`; their intersection lies outside the shared `Xi1(r+1)` line.

Thus these two pairs of nine-lane geometric supports intersect in six lanes,
while the other adjacent geometric supports intersect in five. The arbitrary
tenth `a,b` lanes can create further overlap between the ten-lane supports.
The guaranteed invariant is the complete five-lane shared bridge, not an
exact-five intersection of all ten-lane sets.

## 4. Packed table

One tuple is packed into a `uint32` using five bits per lane:

```text
bits  4..0   lane a
bits  9..5   lane b
bits 14..10  lane c
bits 19..15  lane d
bits 24..20  lane e
bits 31..25  unused (zero)
```

The production table contains `4 * 8 * 5 = 160` words, or 640 bytes. Within
each layer, its five entries are stored in canonical affine-intercept order
`t=0..4`; group zero is the line through the origin. This may differ from the
handwritten group ordering in the original layer functions, but the five
quarter-round groups are disjoint, so their order within one layer does not
change the state result. The origin-anchor regression test checks every legacy
tuple independently of group ordering.

Runtime code only extracts the five indices and executes the same
quarter-round function. It does not derive affine lines or build lookup tables
dynamically.

Regenerate the checked-in table from the repository root with:

```sh
go generate ./internal
```

`research/cmd/genschedule` is the generator entry point. The generated file is
kept in source control so production builds need only the static data.

## 5. Hardcoded arithmetic constants and inverse

The quarter-round XOR constants are the two eight-byte ASCII strings
`"Twister!"` and `" Sarmadi"`, encoded directly as numeric `uint64` constants:

```text
qrConstantA = 0x5477697374657221
qrConstantB = 0x205361726d616469
```

The pre-mix operates in the ring \(\mathbb Z/2^{64}\mathbb Z\), not in the
finite field \(GF(2^{64})\):

$$
y_i=2\sum_jx_j-x_i\pmod{2^{64}}.
$$

Summing the five outputs gives \(\sum_i y_i=9\sum_i x_i\), so inversion needs
the multiplicative inverse of nine modulo \(2^{64}\). Because nine is odd,
that inverse exists. It can be derived with Newton/Hensel iteration:

$$
x_{n+1}=x_n(2-9x_n)\pmod{2^{64}},
$$

starting with \(x_0=1\), which is already the inverse modulo two. Each
iteration doubles the number of correct low-order bits; six iterations give
all 64 bits. The implementation hardcodes the result:

```text
inv9 = 0x8e38e38e38e38e39
```

A unit test verifies \(9\cdot inv9\equiv1\pmod{2^{64}}\).

The post-mix is \(y_i=x_i\oplus(m\ll1)\), where
\(m=x_0\oplus\cdots\oplus x_4\). XORing the five outputs gives
\(m\oplus(m\ll1)\). Over \(GF(2)\), the inverse of this shift-XOR
transformation is the finite geometric series in the left-shift operator.
`inversePrefixXOR` evaluates it with the unrolled shifts 1, 2, 4, 8, 16, and
32; randomized unit tests verify the result.

The five full-width integer multiplications are undone in reverse order. Their
high and low halves are reversed with the corresponding add/subtract and XOR
operations, and each 32-bit rotation is self-inverse. The randomized
quarter-round and full-permutation round-trip tests validate the complete
inverse composition.

## 6. Tests and measurements

Run:

```sh
go test ./...
go test -count=1 -v ./research/statistics
```

The test suite includes:

- packed-word encode/decode and static-table-vs-generator equality;
- lane range, tuple uniqueness, and complete layer partition checks;
- all 32 layer schedules' true C/D incidence and extra-lane property;
- five-lane bridge checks across all round transitions;
- legacy tuple compatibility when all anchors are at the origin;
- 2,000 randomized quarter-round/inverse tests and full-state forward/inverse
  tests for several outer-round counts;
- a deterministic known-answer test for the public 320-bit-seed constructor;
- output bit-balance, one-bit avalanche, and fixed-input-differential smoke tests.

The deterministic smoke-test run currently reports:

| Experiment | Observation |
| --- | ---: |
| 160 random one-bit changes, mean output Hamming distance | 800.73 / 1,600 |
| Same experiment, observed minimum / maximum | 753 / 864 |
| 256 random outputs, fraction of set bits | 0.49898 |
| Fixed input difference (lane 7, bit 29), mean output distance | 802.12 / 1,600 |
| Fixed-difference per-output-bit flip-rate range | 0.396–0.635 |
| All 1,600 one-bit input differences, one random base each: mean distance | 800.45 / 1,600 |
| Same sweep, minimum / maximum individual distance | 735 / 873 |
| Per-input-lane mean-distance range | 796.38–804.56 / 1,600 |

These are reproducible sanity checks using fixed pseudo-random test seeds. They
are not a large-scale differential analysis, a distinguisher search, a proof of
pseudorandomness, or a security evaluation. The empirical results must not be
used as a security claim.
