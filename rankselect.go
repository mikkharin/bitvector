package bitvector

import "math/bits"

const (
	// A superblock covers superWords words (512 bits).
	superWords = 8

	// One select sample per selectSampleRate ones.
	selectSampleRate = 2048
)

// RankSelectBitVector is a bit vector with a two-level rank index and sampled
// select support.
//
// Per 512-bit superblock it stores the absolute count of ones (64 bits), and
// per word the count since the superblock start (16 bits), so Rank1 is O(1).
// It also stores the superblock of every 2048th one; Select1 binary-searches
// superblocks between two samples, scans at most eight word counts, then
// selects within one word. Worst case is O(log(n/512)), reached when two
// samples are far apart; with evenly spread ones the search range is constant.
//
// Select0 works the same way on the zeros, with its own samples, using the
// zero count 512*s - super[s] before superblock s and the same bounds.
//
// The index adds about 37.5% on top of the bits, plus 64 bits per 2048 ones and
// 64 bits per 2048 zeros.
//
// The zero value is an empty vector.
type RankSelectBitVector struct {
	words []uint64
	n     uint64
	ones  uint64

	// super[s] is the number of ones before superblock s; it has a trailing
	// entry for the end of the vector.
	super []uint64
	// blocks[w] is the number of ones between the start of w's superblock and w.
	blocks []uint16
	// samples[j] is the superblock holding the (j*selectSampleRate)-th one.
	samples []uint64
	// zeroSamples[j] is the superblock holding the (j*selectSampleRate)-th zero.
	zeroSamples []uint64
}

var _ BitVector = (*RankSelectBitVector)(nil)

// NewRankSelectBitVector is like [NewPlainBitVector] but builds rank and select
// indexes.
func NewRankSelectBitVector(words []uint64, n uint64) *RankSelectBitVector {
	words = adopt(words, n)
	nw := len(words)
	v := &RankSelectBitVector{
		words:  words,
		n:      n,
		super:  make([]uint64, nw/superWords+1),
		blocks: make([]uint16, nw+1),
	}

	var inSuper uint16
	for w, word := range words {
		if w%superWords == 0 {
			v.super[w/superWords] = v.ones
			inSuper = 0
		}
		v.blocks[w] = inSuper

		c := uint64(bits.OnesCount64(word))
		v.samples = appendSamples(v.samples, v.ones, c, uint64(w/superWords))
		valid := min(wordBits, n-uint64(w)*wordBits)
		v.zeroSamples = appendSamples(v.zeroSamples, uint64(w)*wordBits-v.ones, valid-c, uint64(w/superWords))
		inSuper += uint16(c)
		v.ones += c
	}
	// Sentinels so Rank1(n) needs no special case.
	if nw%superWords == 0 {
		v.super[nw/superWords] = v.ones
		inSuper = 0
	}
	v.blocks[nw] = inSuper
	return v
}

// Len returns the number of bits.
func (v *RankSelectBitVector) Len() uint64 { return v.n }

// Access reports whether bit i is set. It panics if i >= Len().
func (v *RankSelectBitVector) Access(i uint64) bool {
	checkIndex(i, v.n)
	return access(v.words, i)
}

// Rank1 returns the number of ones in [0, end). It panics if end > Len().
func (v *RankSelectBitVector) Rank1(end uint64) uint64 {
	checkEnd(end, v.n)
	if end == 0 {
		return 0
	}
	w := end / wordBits
	rank := v.super[w/superWords] + uint64(v.blocks[w])
	if off := end % wordBits; off != 0 {
		rank += uint64(bits.OnesCount64(v.words[w] & lowMask(off)))
	}
	return rank
}

// Select1 returns the position of the k-th one (zero-based), or false if none.
func (v *RankSelectBitVector) Select1(k uint64) (uint64, bool) {
	if k >= v.ones {
		return 0, false
	}

	// The k-th one is in a superblock between the surrounding samples.
	lo, hi := sampleRange(v.samples, k, uint64(len(v.super)-1))
	lo = lastAtMost(v.super, k, lo, hi)
	rem := k - v.super[lo]

	// Last word in the superblock with count <= rem.
	w := int(lo) * superWords
	last := min(w+superWords-1, len(v.words)-1)
	for w < last && uint64(v.blocks[w+1]) <= rem {
		w++
	}
	rem -= uint64(v.blocks[w])
	return uint64(w)*wordBits + selectInWord(v.words[w], rem), true
}

// Rank0 returns the number of zeros in [0, end). It panics if end > Len().
func (v *RankSelectBitVector) Rank0(end uint64) uint64 { return end - v.Rank1(end) }

// Select0 returns the position of the k-th zero (zero-based), or false if none.
func (v *RankSelectBitVector) Select0(k uint64) (uint64, bool) {
	if k >= v.n-v.ones {
		return 0, false
	}
	const superBits = superWords * wordBits
	zerosBefore := func(s uint64) uint64 { return s*superBits - v.super[s] }

	// Only superblocks that start before n have a valid zero count.
	lo, hi := sampleRange(v.zeroSamples, k, (v.n-1)/superBits)
	lo = lastAtMostFunc(zerosBefore, k, lo, hi)
	rem := k - zerosBefore(lo)

	// Last word in the superblock with zero count <= rem.
	first := int(lo) * superWords
	zerosAt := func(w int) uint64 { return uint64(w-first)*wordBits - uint64(v.blocks[w]) }
	w := first
	last := min(first+superWords-1, len(v.words)-1)
	for w < last && zerosAt(w+1) <= rem {
		w++
	}
	// Padding bits invert to ones, but they come after every real zero.
	return uint64(w)*wordBits + selectInWord(^v.words[w], rem-zerosAt(w)), true
}

// Next1 returns the position of the first one at or after i, or false if there
// is none, including when i >= Len(). It checks the word holding i, then
// selects the next one after it.
func (v *RankSelectBitVector) Next1(i uint64) (uint64, bool) {
	if i >= v.n {
		return 0, false
	}
	if pos, ok := nextInWord(v.words, i); ok {
		return pos, true
	}
	return v.Select1(v.Rank1(min((i/wordBits+1)*wordBits, v.n)))
}

// Prev1 returns the position of the last one at or before i, or false if there
// is none. An i >= Len() is treated as Len()-1. It checks the word holding i,
// then selects the last one before it.
func (v *RankSelectBitVector) Prev1(i uint64) (uint64, bool) {
	if v.n == 0 {
		return 0, false
	}
	i = min(i, v.n-1)
	if pos, ok := prevInWord(v.words, i); ok {
		return pos, true
	}
	k := v.Rank1(i / wordBits * wordBits)
	if k == 0 {
		return 0, false
	}
	return v.Select1(k - 1)
}

// Ones returns the total number of ones.
func (v *RankSelectBitVector) Ones() uint64 { return v.ones }

// SizeInBytes returns the approximate memory used.
func (v *RankSelectBitVector) SizeInBytes() int {
	return 8*(len(v.words)+len(v.super)+len(v.samples)+len(v.zeroSamples)) + 2*len(v.blocks)
}
