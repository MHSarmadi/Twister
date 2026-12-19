# Twister

Twister is an experimental 1600-bit permutation built from 25 64-bit lanes and
five-word `ab2ab` quarter-rounds. The current implementation uses one packed,
round-dependent lookup table for all eight affine layers and includes a full
inverse permutation.

> **Research status:** this is an experimental design. The included tests check
> implementation correctness, invertibility, basic diffusion, and a few
> empirical differential properties. They do not establish cryptographic
> security or suitability for protecting production secrets.

## Implementation

- `Twister.go`: public wrapper, seed constructors, read/inject/wipe, and
  `Permute` / `PermuteInverse`.
- `internal/quarter_round.go`: forward `ab2ab` arithmetic.
- `internal/quarter_round_inverse.go`: exact quarter-round inverse; `9^-1`
  modulo `2^64` is hardcoded.
- `internal/schedule_tables.go`: generated, immutable-by-convention packed
  schedule. Each `uint32` stores five 5-bit lane indices.
- `internal/permutation.go`: one table-driven execution path for all eight
  layers and its reverse.
- `research/`: reproducible schedule construction, table generator, structural
  regression tests, and empirical statistical / differential tests.

## Basic use

```go
seed := [5]uint64{1, 2, 3, 4, 5}
t := twister.NewTwister_320bitSeed(seed)

// Read results from the 25 state lanes.
word := t.Read(0)
_ = word

// Reverses a preceding public t.Permute() call.
t.Permute()
t.PermuteInverse()

t.Wipe()
```

`NewTwister_320bitSeed` injects the five seed words and applies four outer
rounds. `NewTwister_64bitSeed` remains an experimental helper and injects one
word before applying one outer round.

`Wipe` resets the object's logical state, but Go does not guarantee secure
erasure of every compiler/runtime copy or register spill. Do not treat it as a
certified memory-zeroization primitive.

## Development

```sh
go test ./...
go test -race ./...
go test -run '^$' -bench . -benchmem ./internal
```

The packed lookup table is generated from the affine-plane construction in
`research/schedule`:

```sh
go generate ./internal
```

The generator is not used by the runtime permutation. The hardcoded table is
used directly, so no geometry calculations, map lookups, or allocations occur
in the permutation hot path.
