package bitvector

import "math/bits"

// PlainBitVector is a bit vector with no index. Rank1 and Select1 scan the
// words, so they take O(n/64) time.
//
// The zero value is an empty vector.
type PlainBitVector struct {
	words []uint64
	n     uint64
}

var _ BitVector = (*PlainBitVector)(nil)

// NewPlainBitVector creates a vector of n bits; bit i is bit i%64 of words[i/64].
// It takes ownership of words and panics if len(words) is not the exact count
// needed for n bits. Padding bits in the last word are cleared. The caller must
// not modify words, or any slice sharing its memory, afterward.
func NewPlainBitVector(words []uint64, n uint64) *PlainBitVector {
	return &PlainBitVector{words: adopt(words, n), n: n}
}

// Len returns the number of bits.
func (p *PlainBitVector) Len() uint64 { return p.n }

// Access reports whether bit i is set. It panics if i >= Len().
func (p *PlainBitVector) Access(i uint64) bool {
	checkIndex(i, p.n)
	return access(p.words, i)
}

// Rank1 returns the number of ones in [0, end). It panics if end > Len().
func (p *PlainBitVector) Rank1(end uint64) uint64 {
	checkEnd(end, p.n)
	var r uint64
	for _, w := range p.words[:end/wordBits] {
		r += uint64(bits.OnesCount64(w))
	}
	if off := end % wordBits; off != 0 {
		r += uint64(bits.OnesCount64(p.words[end/wordBits] & lowMask(off)))
	}
	return r
}

// Select1 returns the position of the k-th one (zero-based), or false if none.
func (p *PlainBitVector) Select1(k uint64) (uint64, bool) {
	for i, w := range p.words {
		c := uint64(bits.OnesCount64(w))
		if k < c {
			return uint64(i)*wordBits + selectInWord(w, k), true
		}
		k -= c
	}
	return 0, false
}

// Rank0 returns the number of zeros in [0, end). It panics if end > Len().
func (p *PlainBitVector) Rank0(end uint64) uint64 { return end - p.Rank1(end) }

// Select0 returns the position of the k-th zero (zero-based), or false if none.
func (p *PlainBitVector) Select0(k uint64) (uint64, bool) {
	for i, w := range p.words {
		c := min(wordBits, p.n-uint64(i)*wordBits) - uint64(bits.OnesCount64(w))
		if k < c {
			return uint64(i)*wordBits + selectInWord(^w, k), true
		}
		k -= c
	}
	return 0, false
}

// Next1 returns the position of the first one at or after i, or false if there
// is none, including when i >= Len(). It scans the words.
func (p *PlainBitVector) Next1(i uint64) (uint64, bool) {
	if i >= p.n {
		return 0, false
	}
	if pos, ok := nextInWord(p.words, i); ok {
		return pos, true
	}
	for w := i/wordBits + 1; w < uint64(len(p.words)); w++ {
		if x := p.words[w]; x != 0 {
			return w*wordBits + uint64(bits.TrailingZeros64(x)), true
		}
	}
	return 0, false
}

// Prev1 returns the position of the last one at or before i, or false if there
// is none. An i >= Len() is treated as Len()-1. It scans the words.
func (p *PlainBitVector) Prev1(i uint64) (uint64, bool) {
	if p.n == 0 {
		return 0, false
	}
	i = min(i, p.n-1)
	if pos, ok := prevInWord(p.words, i); ok {
		return pos, true
	}
	for w := i / wordBits; w > 0; w-- {
		if x := p.words[w-1]; x != 0 {
			return (w-1)*wordBits + uint64(bits.Len64(x)-1), true
		}
	}
	return 0, false
}

// Ones returns the total number of ones. It takes O(n/64) time.
func (p *PlainBitVector) Ones() uint64 { return p.Rank1(p.n) }

// SizeInBytes returns the approximate memory used.
func (p *PlainBitVector) SizeInBytes() int { return 8 * len(p.words) }
