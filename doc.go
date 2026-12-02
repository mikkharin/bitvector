// Package bitvector implements immutable bit vectors with rank and select
// support.
//
// Five implementations share the [BitVector] interface and trade space for
// query speed:
//
//	type                  extra space   Rank1          Select1
//	PlainBitVector        none          O(n/64)        O(n/64)
//	RankBitVector         100%          O(1)           O(log n)
//	RankSelectBitVector   ~40%          O(1)           O(log n) worst, near-constant if evenly spread
//	SparseBitVector       compressed    O(log n) worst O(log n) worst
//	RRRBitVector          compressed    O(1)           O(log n) worst
//
// The O(log n) worst cases of RankSelectBitVector, SparseBitVector and
// RRRBitVector.Select1 are hinted binary searches, near-constant when the ones
// are spread evenly. SparseBitVector.Rank1 also scans a word per 64 ones in the
// queried bucket.
//
// [SparseBitVector] (Elias–Fano) suits few ones, m of n; [RRRBitVector] suits
// few ones or few zeros. Both are smaller than the raw bits only for such
// skewed data.
//
// Positions and counts are uint64. Out-of-range arguments panic like a slice
// index, except Select1, which reports a missing k-th one with ok == false.
// Rank1 accepts end in [0, Len()].
//
// Vectors are immutable and safe for concurrent use. Bit i lives in word i/64
// at bit i%64 (least significant bit first).
package bitvector
