# bitvector

[![Go Reference](https://pkg.go.dev/badge/github.com/mikkharin/bitvector.svg)](https://pkg.go.dev/github.com/mikkharin/bitvector)
[![CI](https://github.com/mikkharin/bitvector/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/mikkharin/bitvector/actions/workflows/ci.yml)

A small, dependency-free Go library of immutable bit vectors with `Rank1`
(count ones before a position) and `Select1` (find the k-th one), in the spirit
of [succinct data structures](https://en.wikipedia.org/wiki/Succinct_data_structure).
The indexes of the uncompressed types add a constant fraction of the bit array
(about 40% to 100%), so they are practical rather than succinct in the strict
o(n) sense. Two compressed types shrink vectors with rare (or, for RRR, common)
ones.

> Status: an exercise project. The API may change before v1.

## Install

```sh
go get github.com/mikkharin/bitvector
```

Requires Go 1.23+. Standard library only.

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
v.Rank0(4)      // 1: zeros in [0, 4)
v.Select0(0)    // 1, true: position of the first zero
v.Next1(4)      // 6, true: first one at or after position 4
v.Prev1(5)      // 3, true: last one at or before position 5

for i := range bitvector.All1(v) {
	fmt.Println(i) // 0, 2, 3, 6, 9
}
```

Already have the words? Bit `i` is bit `i%64` of `words[i/64]`:

```go
v := bitvector.NewRankSelectBitVector(words, nbits) // takes ownership of words
```

Do not modify `words`, or any slice sharing its memory, after the call: the
vector would no longer be immutable and its indexes would go stale.

## Implementations

All implement `BitVector`, are immutable, and are safe for concurrent use.

| Type | Extra space | `Rank1` | `Select1` | `Select0` |
| --- | --- | --- | --- | --- |
| `PlainBitVector` | none | O(n/64) | O(n/64) | O(n/64) |
| `RankBitVector` | 100%: a 64-bit count per word | O(1) | O(log n) | O(log n) |
| `RankSelectBitVector` | ~40%: superblocks, block counts, select samples | O(1) | O(log n) worst; near-constant when ones are evenly spread | same, on the zeros |
| `SparseBitVector` | Elias–Fano: ≤ m·(2+log₂(n/m)) bits for m ones, e.g. ~2.4% of n at 0.2% ones | O(log n) worst; near-constant when ones are evenly spread | O(log n) worst; near-constant when ones are evenly spread | O(log² n) worst |
| `RRRBitVector` | entropy-compressed: ~17% of n at 0.2% or 99.8% ones, ~110% at 50% | O(1), scans ≤ 31 blocks | O(log n) worst | O(log n) worst |

`Rank0(end)` is `end - Rank1(end)` and costs the same as `Rank1`.
`Next1` and `Prev1` scan the words in `PlainBitVector`; `RankBitVector` and
`RankSelectBitVector` check the word holding `i` first, so they are O(1) when
the neighbouring one is close, and cost a `Rank1` plus a `Select1` otherwise,
as do `SparseBitVector` and `RRRBitVector`. Sizes are
measured on random bits relative to the raw n bits. Select samples for zeros
add 64 bits per 2048 zeros to `RankSelectBitVector` and `RRRBitVector`.

`SparseBitVector` and `RRRBitVector` compress, so they pay off when the ones
are rare or, for RRR, also when the zeros are rare; on random bits at 50%
density they are larger than a plain vector. Their constructors copy what they
need, leaving `words` with the caller.

### How they work

`SparseBitVector` (Elias–Fano). Each position is split into high and low bits
at `l = floor(log₂(n/m))`. The low `l` bits go into a packed array. The high
parts are non-decreasing, so they are written in unary: bucket `h` is a run of
one bits, one per position, ended by a zero. That bit vector has `m + n/2^l`
bits, between `2m` and `3m`, and a select index.

```
ones at 5, 8, 9, 20 in n=24 bits, so l = floor(log2(24/4)) = 2

 position   5 = 1|01    8 = 10|00    9 = 10|01    20 = 101|00   (high|low)
 low array  01 00 01 00
 high bits  one i sets bit (high + i): 1+0, 2+1, 2+2, 5+3 = 1, 3, 4, 8
            bucket:  0   1    2     3  4   5
            bits:    0   10   110   0  0   10   = 0101100010
```

`Select1(k)` is the position of the k-th one in the high bits, minus `k` to
get the bucket, then the k-th low field: `Select1(2)` finds a one at bit 4 of
the high bits, bucket 4-2 = 2, low field 01, so position 2·4+1 = 9. `Rank1`
finds a bucket's range with a select over the zeros, then binary-searches its
low fields. Both selects are hinted binary searches, and the search for the end
of a bucket scans one word per 64 ones in it.

`RRRBitVector` (Raman, Raman, Rao). Bits are cut into 63-bit blocks. A block
with `k` ones is stored as its class `k` (6 bits) and its offset, the index of
the block among all `C(63, k)` blocks of that class, using `ceil(log₂ C(63, k))`
bits. Skewed blocks need few bits, and all-zero or all-one blocks none, so the
offsets take at most `n·H₀` bits plus one bit of rounding per block, and fewer
when the ones are clustered into few blocks. Every 32 blocks the rank and the
offset position are
sampled. `Rank1` sums at most 31 classes after a sample and decodes the start
of one block, one bit per step, using binomial coefficients.

See: P. Elias, "Efficient storage and retrieval by content and address of
static files" (1974); S. Vigna, "Quasi-succinct indices" (2013); R. Raman,
V. Raman, S. S. Rao, "Succinct indexable dictionaries with applications to
encoding k-ary trees, prefix sums and multisets" (2007); D. Okanohara and
K. Sadakane, "Practical entropy-compressed rank/select dictionary" (2007).

`RankSelectBitVector` keeps, per 512-bit superblock, the absolute count of ones
(64 bits) and, per word, the count since the superblock start (16 bits). It also
samples the superblock holding every 2048th one (and, separately, every 2048th
zero, for `Select0`); `Select1` uses the samples to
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
	Rank0(end uint64) uint64               // zeros in [0, end); panics if end > Len()
	Select0(k uint64) (pos uint64, ok bool) // ok == false if there is no k-th zero
	Next1(i uint64) (pos uint64, ok bool)   // first one at or after i; ok == false if none or i >= Len()
	Prev1(i uint64) (pos uint64, ok bool)   // last one at or before i; i >= Len() acts as Len()-1
}
```

`All1(v)` and `All0(v)` are package-level functions returning `iter.Seq[uint64]`,
iterating the positions of ones and zeros in increasing order; break out of the
`for range` loop to stop early. `All0` has no `Next0` to build on, so it walks
the gaps between ones with `Next1` and costs about the same as `All1`, plus one
step per zero.

Every implementation also has `Ones() uint64` and `SizeInBytes() int`.
Constructors panic if `len(words)` does not match `nbits`. Padding bits in the
last word are ignored: the uncompressed types clear them in the words they take
over, and the compressed types leave `words` untouched. Zero values are empty
vectors.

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
