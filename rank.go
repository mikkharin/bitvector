package bitvector

import "math/bits"

// RankBitVector is a bit vector with a 64-bit prefix count per word.
// Rank1 is O(1); Select1 binary-searches the counts. The index doubles the
// memory use; see [RankSelectBitVector] for a smaller one.
//
// The zero value is an empty vector.
type RankBitVector struct {
	words []uint64
	n     uint64
	// counts[i] is the number of ones in words[:i].
	counts []uint64
}

var _ BitVector = (*RankBitVector)(nil)

// NewRankBitVector is like [NewPlainBitVector] but builds a rank index.
func NewRankBitVector(words []uint64, n uint64) *RankBitVector {
	words = adopt(words, n)
	counts := make([]uint64, len(words)+1)
	for i, w := range words {
		counts[i+1] = counts[i] + uint64(bits.OnesCount64(w))
	}
	return &RankBitVector{words: words, n: n, counts: counts}
}

// Len returns the number of bits.
func (r *RankBitVector) Len() uint64 { return r.n }

// Access reports whether bit i is set. It panics if i >= Len().
func (r *RankBitVector) Access(i uint64) bool {
	checkIndex(i, r.n)
	return access(r.words, i)
}

// Rank1 returns the number of ones in [0, end). It panics if end > Len().
func (r *RankBitVector) Rank1(end uint64) uint64 {
	checkEnd(end, r.n)
	if end == 0 {
		return 0
	}
	w := end / wordBits
	rank := r.counts[w]
	if off := end % wordBits; off != 0 {
		rank += uint64(bits.OnesCount64(r.words[w] & lowMask(off)))
	}
	return rank
}

// Select1 returns the position of the k-th one (zero-based), or false if none.
func (r *RankBitVector) Select1(k uint64) (uint64, bool) {
	if k >= r.Ones() {
		return 0, false
	}
	// First word whose cumulative count exceeds k.
	lo, hi := 0, len(r.words)-1
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if r.counts[mid+1] > k {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return uint64(lo)*wordBits + selectInWord(r.words[lo], k-r.counts[lo]), true
}

// Rank0 returns the number of zeros in [0, end). It panics if end > Len().
func (r *RankBitVector) Rank0(end uint64) uint64 { return end - r.Rank1(end) }

// Select0 returns the position of the k-th zero (zero-based), or false if none.
func (r *RankBitVector) Select0(k uint64) (uint64, bool) {
	if k >= r.n-r.Ones() {
		return 0, false
	}
	// First word whose cumulative count of zeros exceeds k. The padding bits
	// of the last word count as zeros but come after every real zero.
	lo, hi := 0, len(r.words)-1
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if uint64(mid+1)*wordBits-r.counts[mid+1] > k {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	rem := k - (uint64(lo)*wordBits - r.counts[lo])
	return uint64(lo)*wordBits + selectInWord(^r.words[lo], rem), true
}

// Next1 returns the position of the first one at or after i, or false if there
// is none, including when i >= Len(). It checks the word holding i, then
// selects the next one after it.
func (r *RankBitVector) Next1(i uint64) (uint64, bool) {
	if i >= r.n {
		return 0, false
	}
	if pos, ok := nextInWord(r.words, i); ok {
		return pos, true
	}
	return r.Select1(r.Rank1(min((i/wordBits+1)*wordBits, r.n)))
}

// Prev1 returns the position of the last one at or before i, or false if there
// is none. An i >= Len() is treated as Len()-1. It checks the word holding i,
// then selects the last one before it.
func (r *RankBitVector) Prev1(i uint64) (uint64, bool) {
	if r.n == 0 {
		return 0, false
	}
	i = min(i, r.n-1)
	if pos, ok := prevInWord(r.words, i); ok {
		return pos, true
	}
	k := r.Rank1(i / wordBits * wordBits)
	if k == 0 {
		return 0, false
	}
	return r.Select1(k - 1)
}

// Ones returns the total number of ones.
func (r *RankBitVector) Ones() uint64 {
	if len(r.counts) == 0 {
		return 0
	}
	return r.counts[len(r.words)]
}

// SizeInBytes returns the approximate memory used.
func (r *RankBitVector) SizeInBytes() int { return 8 * (len(r.words) + len(r.counts)) }
