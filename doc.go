// Package bitvector implements immutable bit vectors with rank and select
// support.
//
// Three implementations share the [BitVector] interface and trade space for
// query speed:
//
//	type                  extra space   Rank1          Select1
//	PlainBitVector        none          O(n/64)        O(n/64)
//	RankBitVector         100%          O(1)           O(log n)
//	RankSelectBitVector   ~40%          O(1)           O(log n) worst, near-constant if evenly spread
//
// Positions and counts are uint64. Out-of-range arguments panic like a slice
// index, except Select1, which reports a missing k-th one with ok == false.
// Rank1 accepts end in [0, Len()].
//
// Vectors are immutable and safe for concurrent use. Bit i lives in word i/64
// at bit i%64 (least significant bit first).
package bitvector
