# bitvector

[![Go Reference](https://pkg.go.dev/badge/github.com/mikkharin/bitvector.svg)](https://pkg.go.dev/github.com/mikkharin/bitvector)
[![CI](https://github.com/mikkharin/bitvector/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/mikkharin/bitvector/actions/workflows/ci.yml)

A small, dependency-free Go library of immutable bit vectors with `Rank1`
(count ones before a position) and `Select1` (find the k-th one), in the spirit
of [succinct data structures](https://en.wikipedia.org/wiki/Succinct_data_structure).
The indexes add a constant fraction of the bit array (about 40% to 100%), so
they are practical rather than succinct in the strict o(n) sense.

> Status: an exercise project. The API may change before v1.

## Install

```sh
go get github.com/mikkharin/bitvector
```

Requires Go 1.22+. Standard library only.

## Usage

```go
b := bitvector.NewBuilder(10)
for _, i := range []uint64{0, 2, 3, 6, 9} {
	b.Set(i)
}
v := b.BuildRankSelect() // bits: 1011001001

v.Len()         // 10
v.Access(3)     // true
v.Rank1(4)      // 3: ones in [0, 4)
v.Select1(3)    // 6, true: position of the fourth one
v.Select1(5)    // 0, false: there is no sixth one
```

Already have the words? Bit `i` is bit `i%64` of `words[i/64]`:

```go
v := bitvector.NewRankSelectBitVector(words, nbits) // takes ownership of words
```

Do not modify `words`, or any slice sharing its memory, after the call: the
vector would no longer be immutable and its indexes would go stale.

## Implementations

All implement `BitVector`, are immutable, and are safe for concurrent use.

| Type | Extra space | `Rank1` | `Select1` |
| --- | --- | --- | --- |
| `PlainBitVector` | none | O(n/64) | O(n/64) |
| `RankBitVector` | 100%: a 64-bit count per word | O(1) | O(log n) |
| `RankSelectBitVector` | ~40%: superblocks, block counts, select samples | O(1) | O(log n) worst; near-constant when ones are evenly spread |

`RankSelectBitVector` keeps, per 512-bit superblock, the absolute count of ones
(64 bits) and, per word, the count since the superblock start (16 bits). It also
samples the superblock holding every 2048th one; `Select1` uses the samples to
narrow a binary search over superblocks, scans at most eight word counters, and
finishes inside one word with `math/bits`. This is a hinted binary search, not a
worst-case O(1) structure such as Clark's or Vigna's select9: a long gap between
two samples costs a binary search over every superblock in the gap.

## API

```go
type BitVector interface {
	Len() uint64
	Access(i uint64) bool                  // panics if i >= Len()
	Rank1(end uint64) uint64               // ones in [0, end); panics if end > Len()
	Select1(k uint64) (pos uint64, ok bool) // ok == false if there is no k-th one
}
```

Every implementation also has `Ones() uint64` and `SizeInBytes() int`.
Constructors panic if `len(words)` does not match `nbits`; padding bits in the
last word are cleared. Zero values are empty vectors.

## Development

```sh
make check   # gofmt, go vet, golangci-lint, tests
make test
make cover
make bench
make fuzz FUZZTIME=1m
```

## License

[MIT](LICENSE)
