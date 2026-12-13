package bitvector

import (
	"fmt"
	"math"
	"math/bits"
)

// BitVector is a read-only sequence of bits supporting rank and select.
type BitVector interface {
	// Len returns the number of bits.
	Len() uint64

	// Access reports whether bit i is set. It panics if i >= Len().
	Access(i uint64) bool

	// Rank1 returns the number of ones in [0, end). It panics if end > Len().
	Rank1(end uint64) uint64

	// Select1 returns the position of the k-th one (zero-based), or false if none.
	Select1(k uint64) (pos uint64, ok bool)

	// Rank0 returns the number of zeros in [0, end). It panics if end > Len().
	Rank0(end uint64) uint64

	// Select0 returns the position of the k-th zero (zero-based), or false if none.
	Select0(k uint64) (pos uint64, ok bool)

	// Next1 returns the position of the first one at or after i, or false if
	// there is none, including when i >= Len().
	Next1(i uint64) (pos uint64, ok bool)

	// Prev1 returns the position of the last one at or before i, or false if
	// there is none. An i >= Len() is treated as Len()-1.
	Prev1(i uint64) (pos uint64, ok bool)
}

const wordBits = 64

func wordsFor(nbits uint64) int {
	n := nbits / wordBits
	if nbits%wordBits != 0 {
		n++
	}
	if n > math.MaxInt {
		panic(fmt.Sprintf("bitvector: %d bits is too large for this platform", nbits))
	}
	return int(n)
}

func checkWordCount(words []uint64, n uint64) {
	if want := wordsFor(n); len(words) != want {
		panic(fmt.Sprintf("bitvector: %d bits need %d words, got %d", n, want, len(words)))
	}
}

// adopt checks the word count and clears padding bits in the last word.
func adopt(words []uint64, n uint64) []uint64 {
	checkWordCount(words, n)
	if off := n % wordBits; off != 0 {
		words[len(words)-1] &= lowMask(off)
	}
	return words
}

// lowMask returns the low n bits set; n must be < 64.
func lowMask(n uint64) uint64 { return 1<<n - 1 }

func checkIndex(i, n uint64) {
	if i >= n {
		panic(fmt.Sprintf("bitvector: index %d out of range [0:%d)", i, n))
	}
}

func checkEnd(end, n uint64) {
	if end > n {
		panic(fmt.Sprintf("bitvector: rank end %d out of range [0:%d]", end, n))
	}
}

func access(words []uint64, i uint64) bool {
	return words[i/wordBits]>>(i%wordBits)&1 == 1
}

// nextInWord returns the first set bit at or after i within the word holding
// bit i; i must be in range.
func nextInWord(words []uint64, i uint64) (uint64, bool) {
	x := words[i/wordBits] & (math.MaxUint64 << (i % wordBits))
	if x == 0 {
		return 0, false
	}
	return i/wordBits*wordBits + uint64(bits.TrailingZeros64(x)), true
}

// prevInWord returns the last set bit at or before i within the word holding
// bit i; i must be in range.
func prevInWord(words []uint64, i uint64) (uint64, bool) {
	x := words[i/wordBits] & (math.MaxUint64 >> (wordBits - 1 - i%wordBits))
	if x == 0 {
		return 0, false
	}
	return i/wordBits*wordBits + uint64(bits.Len64(x)-1), true
}

// next1 and prev1 implement Next1 and Prev1 with one rank and one select.
func next1(v BitVector, i uint64) (uint64, bool) {
	if i >= v.Len() {
		return 0, false
	}
	return v.Select1(v.Rank1(i))
}

func prev1(v BitVector, i uint64) (uint64, bool) {
	n := v.Len()
	if n == 0 {
		return 0, false
	}
	r := v.Rank1(min(i, n-1) + 1)
	if r == 0 {
		return 0, false
	}
	return v.Select1(r - 1)
}

// selectInWord returns the position of the k-th (zero-based) set bit of w.
// Go has no PDEP intrinsic, so it narrows the word by halves with popcount.
func selectInWord(w, k uint64) uint64 {
	var pos uint64
	for shift := uint(32); shift > 0; shift >>= 1 {
		if c := uint64(bits.OnesCount64(w & lowMask(uint64(shift)))); k >= c {
			k -= c
			w >>= shift
			pos += uint64(shift)
		}
	}
	return pos
}
