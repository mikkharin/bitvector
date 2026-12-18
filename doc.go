// Package bitvector implements immutable bit vectors with rank and select
// support.
//
// Five implementations share the [BitVector] interface and trade space for
// query speed:
//
//	type                  extra space   Rank1          Select1                                         Select0
//	PlainBitVector        none          O(n/64)        O(n/64)                                         O(n/64)
//	RankBitVector         100%          O(1)           O(log n)                                        O(log n)
//	RankSelectBitVector   ~40%          O(1)           O(log n) worst, near-constant if evenly spread  same
//	SparseBitVector       compressed    O(log n) worst O(log n) worst                                  O(log² n) worst
//	RRRBitVector          compressed    O(1)           O(log n) worst                                  O(log n) worst
//
// Rank0 is end - Rank1(end). The O(log n) worst cases of RankSelectBitVector,
// SparseBitVector and RRRBitVector selects are hinted binary searches,
// near-constant when the ones (or zeros) are spread evenly. SparseBitVector.Rank1
// also scans a word per 64 ones in the queried bucket.
//
// [SparseBitVector] (Elias–Fano) suits few ones, m of n; [RRRBitVector] suits
// few ones or few zeros. Both are smaller than the raw bits only for such
// skewed data.
//
// Positions and counts are uint64. Out-of-range arguments panic like a slice
// index, except Select1 and Select0, which report a missing k-th one or zero
// with ok == false, and Next1 and Prev1, which report a missing neighbour the
// same way. Rank1 and Rank0 accept end in [0, Len()]. Next1(i) with i >= Len()
// finds nothing, and Prev1(i) with i >= Len() starts from the last bit.
//
// Next1 and Prev1 scan words in PlainBitVector. RankBitVector and
// RankSelectBitVector look at the word holding i first and otherwise, like the
// other types, use one Rank1 and one Select1.
//
// Vectors are immutable and safe for concurrent use. Bit i lives in word i/64
// at bit i%64 (least significant bit first).
//
// [All1] and [All0] iterate positions of ones and zeros in increasing order;
// both stop early if the range loop breaks.
package bitvector
