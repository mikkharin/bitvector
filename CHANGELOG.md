# Changelog

All notable changes to this project are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
follows [Semantic Versioning](https://semver.org/).

## [0.1.0]

### Added

- `BitVector` interface: `Len`, `Access`, `Rank1`, `Select1`.
- `PlainBitVector`: raw 64-bit words, no index.
- `RankBitVector`: per-word prefix counts for O(1) rank.
- `RankSelectBitVector`: two-level rank index plus select samples.
- `Builder` and `New*BitVector(words, n)` constructors.
- `Ones` and `SizeInBytes` on all implementations.

## [0.2.0]

### Added

- `SparseBitVector`: Elias–Fano compressed vector for few ones.
- `RRRBitVector`: entropy-compressed vector (Raman, Raman, Rao).
- `Builder.BuildSparse` and `Builder.BuildRRR`.
