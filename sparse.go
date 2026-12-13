package bitvector

import (
	"math"
	"math/bits"
)

// SparseBitVector is an Elias–Fano compressed bit vector, suited to vectors
// with few ones.
//
// With m ones in n bits, each position is split at l = floor(log2(n/m)): the
// low l bits are stored verbatim in a packed array, and the high parts, which
// are non-decreasing, are stored as a unary-coded bit vector: the i-th one with
// high part h sets bit h+i. The bit vector is indexed for select, so:
//
//   - Select1 reads one position of the high bit vector and one low field.
//   - Rank1 and Access find the bucket of positions sharing a high part with
//     one select of zeros and a word scan to the zero ending the bucket, then
//     binary-search its low fields. A bucket holds at most n/m ones, and about
//     one or two when ones are spread evenly.
//
// The selects are hinted binary searches, as in [RankSelectBitVector], so a
// query takes O(log n) in the worst case and near-constant time when the ones
// are spread evenly. The scan reads about one word per 64 ones in the bucket,
// at most n/(64m) words.
//
// The data takes at most m*(2+log2(n/m)) bits, plus the select index over the
// high bits (about 40% of their m+n/2^l bits, which is between 2m and 3m).
// That is far below n when m << n, and more than n when the vector is dense;
// prefer [RankSelectBitVector] if more than a few percent of the bits are set.
//
// See P. Elias, "Efficient storage and retrieval by content and address of
// static files", J. ACM 21(2), 1974, and S. Vigna, "Quasi-succinct indices",
// WSDM 2013.
//
// The zero value is an empty vector.
type SparseBitVector struct {
	n    uint64
	ones uint64

	// l is the number of low bits kept per position.
	l uint
	// low holds ones fields of l bits each.
	low []uint64
	// high has ones+buckets bits: each bucket b (positions p with p>>l == b)
	// is a run of one bits, one per position, ended by a zero.
	high RankSelectBitVector
}

var _ BitVector = (*SparseBitVector)(nil)

// NewSparseBitVector builds a vector from words laid out as in
// [NewPlainBitVector]. Unlike the other constructors it neither keeps nor
// modifies words, so the caller may reuse them.
func NewSparseBitVector(words []uint64, n uint64) *SparseBitVector {
	checkWordCount(words, n)
	v := &SparseBitVector{n: n}
	for w := range words {
		v.ones += uint64(bits.OnesCount64(maskedWord(words, n, w)))
	}
	if v.ones == 0 {
		return v
	}

	v.l = uint(bits.Len64(n/v.ones)) - 1
	buckets := (n-1)>>v.l + 1
	v.low = make([]uint64, wordsFor(v.ones*uint64(v.l)))
	high := make([]uint64, wordsFor(v.ones+buckets))

	var i uint64
	for w := range words {
		for x := maskedWord(words, n, w); x != 0; x &= x - 1 {
			p := uint64(w)*wordBits + uint64(bits.TrailingZeros64(x))
			writeBits(v.low, i*uint64(v.l), v.l, p&lowMask(uint64(v.l)))
			h := p>>v.l + i
			high[h/wordBits] |= 1 << (h % wordBits)
			i++
		}
	}
	v.high = *NewRankSelectBitVector(high, v.ones+buckets)
	return v
}

// Len returns the number of bits.
func (v *SparseBitVector) Len() uint64 { return v.n }

// Ones returns the total number of ones.
func (v *SparseBitVector) Ones() uint64 { return v.ones }

// Access reports whether bit i is set. It panics if i >= Len().
func (v *SparseBitVector) Access(i uint64) bool {
	checkIndex(i, v.n)
	if v.ones == 0 {
		return false
	}
	first, last := v.bucket(i >> v.l)
	x := i & lowMask(uint64(v.l))
	at := v.lowerBound(first, last, x)
	return at < last && v.lowAt(at) == x
}

// Rank1 returns the number of ones in [0, end). It panics if end > Len().
func (v *SparseBitVector) Rank1(end uint64) uint64 {
	checkEnd(end, v.n)
	if end == v.n {
		return v.ones
	}
	if end == 0 || v.ones == 0 {
		return 0
	}
	first, last := v.bucket(end >> v.l)
	return v.lowerBound(first, last, end&lowMask(uint64(v.l)))
}

// Select1 returns the position of the k-th one (zero-based), or false if none.
func (v *SparseBitVector) Select1(k uint64) (uint64, bool) {
	if k >= v.ones {
		return 0, false
	}
	p, _ := v.high.Select1(k)
	// k ones and (p-k) zeros precede the k-th one, so it is in bucket p-k.
	return (p-k)<<v.l | v.lowAt(k), true
}

// Rank0 returns the number of zeros in [0, end). It panics if end > Len().
func (v *SparseBitVector) Rank0(end uint64) uint64 { return end - v.Rank1(end) }

// Select0 returns the position of the k-th zero (zero-based), or false if none.
//
// It binary-searches the buckets for the last one that starts after at most k
// zeros, then binary-searches within it for the gap holding the k-th zero.
func (v *SparseBitVector) Select0(k uint64) (uint64, bool) {
	if k >= v.n-v.ones {
		return 0, false
	}
	if v.ones == 0 {
		return k, true
	}

	buckets := (v.n-1)>>v.l + 1
	zerosBefore := func(h uint64) uint64 {
		first, _ := v.bucketStart(h)
		return h<<v.l - first
	}
	// At most m ones precede the k-th zero, so it is at a position in [k, k+m].
	hi := min(buckets-1, (k+v.ones)>>v.l)
	h := lastAtMostFunc(zerosBefore, k, k>>v.l, hi)
	rem := k - zerosBefore(h)

	// The k-th zero is the rem-th zero of the bucket: in the first gap where
	// low field - (ones before it in the bucket) exceeds rem.
	first, last := v.bucket(h)
	lo, hi := first, last
	for lo < hi {
		mid := lo + (hi-lo)/2
		if v.lowAt(mid)-(mid-first) > rem {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return h<<v.l | (rem + lo - first), true
}

// Next1 returns the position of the first one at or after i, or false if there
// is none, including when i >= Len(). It costs a Rank1 and a Select1.
func (v *SparseBitVector) Next1(i uint64) (uint64, bool) { return next1(v, i) }

// Prev1 returns the position of the last one at or before i, or false if there
// is none. An i >= Len() is treated as Len()-1. It costs a Rank1 and a Select1.
func (v *SparseBitVector) Prev1(i uint64) (uint64, bool) { return prev1(v, i) }

// SizeInBytes returns the approximate memory used.
func (v *SparseBitVector) SizeInBytes() int {
	return 8*len(v.low) + v.high.SizeInBytes()
}

func (v *SparseBitVector) lowAt(i uint64) uint64 {
	return readBits(v.low, i*uint64(v.l), v.l)
}

// bucketStart returns the number of ones before bucket h, which is the index
// of its first one, and the position in the high bit vector just after the
// zero ending bucket h-1 (0 for the first bucket).
func (v *SparseBitVector) bucketStart(h uint64) (first, from uint64) {
	if h == 0 {
		return 0, 0
	}
	// The zero ending bucket h-1 has h-1 zeros and p-(h-1) ones before it.
	p, _ := v.high.Select0(h - 1)
	return p - (h - 1), p + 1
}

// bucket returns the half-open range of indexes of the ones whose position has
// high part h, where h is less than the number of buckets.
func (v *SparseBitVector) bucket(h uint64) (first, last uint64) {
	first, from := v.bucketStart(h)
	// The zero ending bucket h has h zeros before it.
	return first, nextZero(&v.high, from) - h
}

// nextZero returns the position of the first zero of v at or after from, which
// must exist.
func nextZero(v *RankSelectBitVector, from uint64) uint64 {
	w := int(from / wordBits)
	x := ^v.words[w] & (math.MaxUint64 << (from % wordBits))
	for x == 0 {
		w++
		x = ^v.words[w]
	}
	return uint64(w)*wordBits + uint64(bits.TrailingZeros64(x))
}

// lowerBound returns the first index in [first, last) whose low field is at
// least x, or last if there is none.
func (v *SparseBitVector) lowerBound(first, last, x uint64) uint64 {
	for first < last {
		mid := first + (last-first)/2
		if v.lowAt(mid) < x {
			first = mid + 1
		} else {
			last = mid
		}
	}
	return first
}
