package bitvector

import "math/bits"

const (
	// rrrBlock is the number of bits per block. A class (the block's popcount)
	// is 0..63, which takes exactly six bits.
	rrrBlock     = 63
	rrrClassBits = 6

	// rrrSuper is the number of blocks between rank and offset samples.
	rrrSuper = 32
)

// binom[i][k] is the binomial coefficient C(i, k). C(63, 31) < 2^60, so the
// table never overflows.
var binom = func() (t [64][64]uint64) {
	for i := range t {
		t[i][0] = 1
		for k := 1; k <= i; k++ {
			t[i][k] = t[i-1][k-1] + t[i-1][k]
		}
	}
	return t
}()

// rrrWidth[k] is the number of bits needed to number the C(63, k) blocks of
// class k. It is 0 for the all-zero and all-one blocks.
var rrrWidth = func() (w [rrrBlock + 1]uint) {
	for k := range w {
		w[k] = uint(bits.Len64(binom[rrrBlock][k] - 1))
	}
	return w
}()

// RRRBitVector is an entropy-compressed bit vector after Raman, Raman and Rao.
// It shrinks vectors whose ones are rare or whose zeros are rare.
//
// The bits are cut into 63-bit blocks. A block with k ones is stored as its
// class k (6 bits) and its offset: the index of the block among all C(63, k)
// blocks of that class, in a fixed order (the combinatorial number system),
// using ceil(log2 C(63, k)) bits. A skewed block needs few offset bits, and
// all-zero and all-one blocks need none, so the offsets take at most n*H0 bits
// plus one bit of rounding per block, where H0 is the empirical entropy of the
// bits, and fewer when the ones are clustered into few blocks. Blocks have
// varying lengths, so every 32 blocks the vector samples the number of ones
// before them and the position of their offsets.
//
// Rank1 and Access read up to 31 classes from the preceding sample, then decode
// part of one block, which takes O(1) time. Select1 first narrows the sample
// with a binary search over the samples between two select samples, so it takes
// O(log n) in the worst case and near-constant time when the ones are spread
// evenly. The scans make queries slower than [RankSelectBitVector]'s: it trades
// speed for space.
//
// The space is 6 bits per block for classes (9.5%), 128 bits per 32 blocks for
// samples (6.3%), the offsets, and 64 bits per 2048 ones and zeros. Random bits
// with density 1/2 do not compress: the total is then about 110% of n.
//
// See R. Raman, V. Raman and S. S. Rao, "Succinct indexable dictionaries with
// applications to encoding k-ary trees, prefix sums and multisets", ACM
// Trans. Algorithms 3(4), 2007.
//
// The zero value is an empty vector.
type RRRBitVector struct {
	n    uint64
	ones uint64

	// classes holds one 6-bit class per block.
	classes []uint64
	// offsets holds the variable-width offsets of all blocks, back to back.
	offsets []uint64

	// For superblock s (rrrSuper blocks), with a trailing entry for the end:
	// rankSamples[s] is the number of ones before it, and offsetSamples[s] is
	// the bit position of its first offset.
	rankSamples   []uint64
	offsetSamples []uint64
	// selectSamples[j] is the superblock holding the (j*selectSampleRate)-th one.
	selectSamples []uint64
	// zeroSamples[j] is the superblock holding the (j*selectSampleRate)-th zero.
	zeroSamples []uint64
}

var _ BitVector = (*RRRBitVector)(nil)

// NewRRRBitVector builds a vector from words laid out as in
// [NewPlainBitVector]. Unlike the other constructors it neither keeps nor
// modifies words, so the caller may reuse them.
func NewRRRBitVector(words []uint64, n uint64) *RRRBitVector {
	checkWordCount(words, n)
	blocks := n / rrrBlock
	if n%rrrBlock != 0 {
		blocks++
	}
	v := &RRRBitVector{
		n:             n,
		classes:       make([]uint64, wordsFor(blocks*rrrClassBits)),
		rankSamples:   make([]uint64, blocks/rrrSuper+1),
		offsetSamples: make([]uint64, blocks/rrrSuper+1),
	}

	var offsetBits uint64
	for b := range blocks {
		if b%rrrSuper == 0 {
			v.rankSamples[b/rrrSuper] = v.ones
			v.offsetSamples[b/rrrSuper] = offsetBits
		}
		k := uint(bits.OnesCount64(blockAt(words, n, b)))
		writeBits(v.classes, b*rrrClassBits, rrrClassBits, uint64(k))
		v.selectSamples = appendSamples(v.selectSamples, v.ones, uint64(k), b/rrrSuper)
		zeros := min(rrrBlock, n-b*rrrBlock) - uint64(k)
		v.zeroSamples = appendSamples(v.zeroSamples, b*rrrBlock-v.ones, zeros, b/rrrSuper)
		v.ones += uint64(k)
		offsetBits += uint64(rrrWidth[k])
	}
	if blocks%rrrSuper == 0 {
		v.rankSamples[blocks/rrrSuper] = v.ones
		v.offsetSamples[blocks/rrrSuper] = offsetBits
	}

	v.offsets = make([]uint64, wordsFor(offsetBits))
	var pos uint64
	for b := range blocks {
		k := v.class(b)
		writeBits(v.offsets, pos, rrrWidth[k], encodeBlock(blockAt(words, n, b), k))
		pos += uint64(rrrWidth[k])
	}
	return v
}

// Len returns the number of bits.
func (v *RRRBitVector) Len() uint64 { return v.n }

// Ones returns the total number of ones.
func (v *RRRBitVector) Ones() uint64 { return v.ones }

// Access reports whether bit i is set. It panics if i >= Len().
func (v *RRRBitVector) Access(i uint64) bool {
	checkIndex(i, v.n)
	b := i / rrrBlock
	_, pos := v.scan(b)
	k := v.class(b)
	return blockBit(k, readBits(v.offsets, pos, rrrWidth[k]), uint(i%rrrBlock))
}

// Rank1 returns the number of ones in [0, end). It panics if end > Len().
func (v *RRRBitVector) Rank1(end uint64) uint64 {
	checkEnd(end, v.n)
	if end == v.n {
		return v.ones
	}
	b, r := end/rrrBlock, uint(end%rrrBlock)
	rank, pos := v.scan(b)
	if r > 0 {
		k := v.class(b)
		rank += blockRank(k, readBits(v.offsets, pos, rrrWidth[k]), r)
	}
	return rank
}

// Select1 returns the position of the k-th one (zero-based), or false if none.
func (v *RRRBitVector) Select1(k uint64) (uint64, bool) {
	if k >= v.ones {
		return 0, false
	}
	lo, hi := sampleRange(v.selectSamples, k, uint64(len(v.rankSamples)-1))
	s := lastAtMost(v.rankSamples, k, lo, hi)
	rem, pos := k-v.rankSamples[s], v.offsetSamples[s]

	// The k-th one is in the first block whose class exceeds the remainder.
	b := s * rrrSuper
	c := v.class(b)
	for uint64(c) <= rem {
		rem -= uint64(c)
		pos += uint64(rrrWidth[c])
		b++
		c = v.class(b)
	}
	o := readBits(v.offsets, pos, rrrWidth[c])
	return b*rrrBlock + uint64(blockSelect(c, o, rem)), true
}

// Rank0 returns the number of zeros in [0, end). It panics if end > Len().
func (v *RRRBitVector) Rank0(end uint64) uint64 { return end - v.Rank1(end) }

// Select0 returns the position of the k-th zero (zero-based), or false if none.
func (v *RRRBitVector) Select0(k uint64) (uint64, bool) {
	if k >= v.n-v.ones {
		return 0, false
	}
	const superBits = rrrSuper * rrrBlock
	zerosBefore := func(s uint64) uint64 { return s*superBits - v.rankSamples[s] }

	// Only superblocks that start before n have a valid zero count.
	lo, hi := sampleRange(v.zeroSamples, k, (v.n-1)/superBits)
	s := lastAtMostFunc(zerosBefore, k, lo, hi)
	rem, pos := k-zerosBefore(s), v.offsetSamples[s]

	// The k-th zero is in the first block with more zeros than the remainder.
	// The last block is short, so its zeros are counted up to n only.
	b := s * rrrSuper
	c := v.class(b)
	for {
		z := min(rrrBlock, v.n-b*rrrBlock) - uint64(c)
		if rem < z {
			break
		}
		rem -= z
		pos += uint64(rrrWidth[c])
		b++
		c = v.class(b)
	}
	o := readBits(v.offsets, pos, rrrWidth[c])
	return b*rrrBlock + uint64(blockSelect0(c, o, rem)), true
}

// Next1 returns the position of the first one at or after i, or false if there
// is none, including when i >= Len(). It costs a Rank1 and a Select1.
func (v *RRRBitVector) Next1(i uint64) (uint64, bool) { return next1(v, i) }

// Prev1 returns the position of the last one at or before i, or false if there
// is none. An i >= Len() is treated as Len()-1. It costs a Rank1 and a Select1.
func (v *RRRBitVector) Prev1(i uint64) (uint64, bool) { return prev1(v, i) }

// SizeInBytes returns the approximate memory used.
func (v *RRRBitVector) SizeInBytes() int {
	return 8 * (len(v.classes) + len(v.offsets) + len(v.rankSamples) +
		len(v.offsetSamples) + len(v.selectSamples) + len(v.zeroSamples))
}

func (v *RRRBitVector) class(b uint64) uint {
	return uint(readBits(v.classes, b*rrrClassBits, rrrClassBits))
}

// scan returns the number of ones before block b and the bit position of its
// offset, summing the classes since the last sample.
func (v *RRRBitVector) scan(b uint64) (rank, pos uint64) {
	s := b / rrrSuper
	rank, pos = v.rankSamples[s], v.offsetSamples[s]
	for i := s * rrrSuper; i < b; i++ {
		k := v.class(i)
		rank += uint64(k)
		pos += uint64(rrrWidth[k])
	}
	return rank, pos
}

// blockAt returns block b of the n-bit vector in words, with bit j of the block
// at bit j of the result. Bits at or after n read as zero.
func blockAt(words []uint64, n, b uint64) uint64 {
	p := b * rrrBlock
	w, off := p/wordBits, p%wordBits
	x := words[w] >> off
	if off+rrrBlock > wordBits && int(w)+1 < len(words) {
		x |= words[w+1] << (wordBits - off)
	}
	x &= lowMask(min(rrrBlock, n-p))
	return x
}

// encodeBlock returns the offset of block x with k ones among the C(63, k)
// blocks of its class. Walking from bit 0, a one at bit j that leaves r ones to
// place (itself included) skips the C(62-j, r) blocks with a zero there:
// the offset is the sum of those counts, so it lies in [0, C(63, k)).
func encodeBlock(x uint64, k uint) uint64 {
	var o uint64
	for j := uint(0); k > 0; j++ {
		if x>>j&1 == 1 {
			o += binom[rrrBlock-1-j][k]
			k--
		}
	}
	return o
}

// The block functions below invert encodeBlock one bit at a time from bit 0,
// so queries about the start of a block decode only part of it: bit j is one
// iff the remaining offset is at least C(62-j, k) for the k ones left.

// blockRank returns the number of ones among the first r bits of the block.
func blockRank(k uint, o uint64, r uint) uint64 {
	var ones uint64
	for j := uint(0); j < r && k > 0; j++ {
		if c := binom[rrrBlock-1-j][k]; o >= c {
			o -= c
			k--
			ones++
		}
	}
	return ones
}

// blockBit reports whether bit j of the block is set.
func blockBit(k uint, o uint64, j uint) bool {
	for i := uint(0); i < j && k > 0; i++ {
		if c := binom[rrrBlock-1-i][k]; o >= c {
			o -= c
			k--
		}
	}
	return k > 0 && o >= binom[rrrBlock-1-j][k]
}

// blockSelect returns the position in the block of its rem-th (zero-based) one,
// where rem < k.
func blockSelect(k uint, o uint64, rem uint64) uint {
	for j := uint(0); ; j++ {
		if c := binom[rrrBlock-1-j][k]; o >= c {
			if rem == 0 {
				return j
			}
			rem--
			o -= c
			k--
		}
	}
}

// blockSelect0 returns the position in the block of its rem-th (zero-based)
// zero, where rem is less than the number of zeros. Like blockSelect it
// follows the decoding of encodeBlock, taking a zero wherever no one is placed.
func blockSelect0(k uint, o uint64, rem uint64) uint {
	for j := uint(0); ; j++ {
		if k > 0 && o >= binom[rrrBlock-1-j][k] {
			o -= binom[rrrBlock-1-j][k]
			k--
		} else {
			if rem == 0 {
				return j
			}
			rem--
		}
	}
}
