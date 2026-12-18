# Changelog

All notable changes to this project are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.3.0]

### Added

- `Rank0` and `Select0` on `BitVector` and all implementations.
- `Next1` and `Prev1` (successor and predecessor of a one) on `BitVector` and
  all implementations.
- `All1` and `All0`, package-level `iter.Seq[uint64]` iterators over the
  positions of ones and zeros, usable with `for range` and stoppable with
  `break`.

### Changed

- `BitVector` gained `Rank0`, `Select0`, `Next1` and `Prev1`, so external
  implementations of the interface must add them.
- `RankSelectBitVector` and `RRRBitVector` keep samples of every 2048th zero
  (64 bits per 2048 zeros); `SparseBitVector` now uses those of its high bits.
- Raised the minimum Go version to 1.23, for `for range` over `iter.Seq`.

## [0.2.0]

### Added

- `SparseBitVector`: Elias–Fano compressed vector for few ones.
- `RRRBitVector`: entropy-compressed vector (Raman, Raman, Rao).
- `Builder.BuildSparse` and `Builder.BuildRRR`.

## [0.1.0]

### Added

- `BitVector` interface: `Len`, `Access`, `Rank1`, `Select1`.
- `PlainBitVector`: raw 64-bit words, no index.
- `RankBitVector`: per-word prefix counts for O(1) rank.
- `RankSelectBitVector`: two-level rank index plus select samples.
- `Builder` and `New*BitVector(words, n)` constructors.
- `Ones` and `SizeInBytes` on all implementations.
