package bitvector

import (
	"math"
	"math/bits"
	"math/rand/v2"
	"sort"
	"testing"
)

// naiveSelectInWord scans for the k-th set bit.
func naiveSelectInWord(w, k uint64) uint64 {
	for pos := uint64(0); pos < 64; pos++ {
		if w>>pos&1 == 1 {
			if k == 0 {
				return pos
			}
			k--
		}
	}
	panic("k >= popcount(w)")
}

func checkSelectInWord(t *testing.T, w uint64) {
	t.Helper()
	for k := range uint64(bits.OnesCount64(w)) {
		if got, want := selectInWord(w, k), naiveSelectInWord(w, k); got != want {
			t.Fatalf("selectInWord(%#x, %d) = %d, want %d", w, k, got, want)
		}
	}
}

func TestSelectInWord(t *testing.T) {
	for _, w := range []uint64{1, 2, 1 << 63, math.MaxUint64, 0xaaaaaaaaaaaaaaaa, 0x5555555555555555, 0x8000000000000001} {
		checkSelectInWord(t, w)
	}
	for pos := range 64 {
		checkSelectInWord(t, 1<<pos)
	}
	r := rand.New(rand.NewPCG(1, 1))
	for range 20_000 {
		checkSelectInWord(t, r.Uint64())
		checkSelectInWord(t, r.Uint64()&r.Uint64()&r.Uint64()) // sparse
	}
}

func FuzzSelectInWord(f *testing.F) {
	f.Add(uint64(1))
	f.Add(uint64(math.MaxUint64))
	f.Add(uint64(0x8000000000000001))
	f.Fuzz(func(t *testing.T, w uint64) { checkSelectInWord(t, w) })
}

func TestWordsFor(t *testing.T) {
	for nbits, want := range map[uint64]int{0: 0, 1: 1, 63: 1, 64: 1, 65: 2, 127: 2, 128: 2, 129: 3} {
		if got := wordsFor(nbits); got != want {
			t.Errorf("wordsFor(%d) = %d, want %d", nbits, got, want)
		}
	}
}

// wordsFor must not overflow near MaxUint64.
func TestWordsForNoOverflow(t *testing.T) {
	if bits.UintSize != 64 {
		t.Skip("see TestWordsForTooLargePanics for 32-bit platforms")
	}
	if got := uint64(wordsFor(math.MaxUint64)); got != 1<<58 {
		t.Errorf("wordsFor(MaxUint64) = %d, want %d", got, uint64(1)<<58)
	}
}

// On 32-bit platforms the word count of a huge vector does not fit in an int.
func TestWordsForTooLargePanics(t *testing.T) {
	if bits.UintSize != 32 {
		t.Skip("word counts always fit in int on 64-bit platforms")
	}
	defer func() {
		if recover() == nil {
			t.Error("wordsFor(1<<38) did not panic")
		}
	}()
	wordsFor(1 << 38)
}

// The sentinel entries that make Rank1(Len()) branch-free.
func TestRankSelectIndexShape(t *testing.T) {
	for _, nw := range []int{0, 1, 7, 8, 9, 16, 17} {
		v := NewRankSelectBitVector(make([]uint64, nw), uint64(nw)*wordBits)
		if want := nw/superWords + 1; len(v.super) != want {
			t.Errorf("%d words: len(super) = %d, want %d", nw, len(v.super), want)
		}
		if want := nw + 1; len(v.blocks) != want {
			t.Errorf("%d words: len(blocks) = %d, want %d", nw, len(v.blocks), want)
		}
	}
}

func TestReadWriteBits(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 3))
	for width := uint(0); width < 64; width++ {
		const fields = 200
		words := make([]uint64, wordsFor(fields*uint64(width)))
		want := make([]uint64, fields)
		for i := range want {
			want[i] = r.Uint64() & lowMask(uint64(width))
			writeBits(words, uint64(i)*uint64(width), width, want[i])
		}
		for i, w := range want {
			if got := readBits(words, uint64(i)*uint64(width), width); got != w {
				t.Fatalf("width %d: field %d = %#x, want %#x", width, i, got, w)
			}
		}
	}
}

func TestMaskedWord(t *testing.T) {
	words := []uint64{math.MaxUint64, math.MaxUint64}
	if got := maskedWord(words, 128, 1); got != math.MaxUint64 {
		t.Errorf("full last word = %#x", got)
	}
	if got := maskedWord(words, 70, 1); got != lowMask(6) {
		t.Errorf("last word of 70 bits = %#x, want %#x", got, lowMask(6))
	}
	if got := maskedWord(words, 70, 0); got != math.MaxUint64 {
		t.Errorf("non-last word = %#x", got)
	}
	if words[1] != math.MaxUint64 {
		t.Error("maskedWord modified its input")
	}
}

func TestBinomial(t *testing.T) {
	if binom[63][31] != 916312070471295267 || binom[63][32] != 916312070471295267 {
		t.Errorf("C(63, 31) = %d, C(63, 32) = %d", binom[63][31], binom[63][32])
	}
	for k := range rrrWidth {
		if rrrWidth[k] != rrrWidth[rrrBlock-k] {
			t.Errorf("rrrWidth[%d] = %d != rrrWidth[%d] = %d", k, rrrWidth[k], rrrBlock-k, rrrWidth[rrrBlock-k])
		}
		if c := binom[rrrBlock][k]; uint64(1)<<rrrWidth[k] < c || (c > 1 && uint64(1)<<(rrrWidth[k]-1) >= c) {
			t.Errorf("rrrWidth[%d] = %d is not ceil(log2 %d)", k, rrrWidth[k], c)
		}
	}
	if rrrWidth[0] != 0 || rrrWidth[rrrBlock] != 0 {
		t.Error("all-zero and all-one blocks must need no offset bits")
	}
}

// checkBlock checks every block operation against the plain bits of x.
func checkBlock(t *testing.T, x uint64) {
	t.Helper()
	k := uint(bits.OnesCount64(x))
	o := encodeBlock(x, k)
	if o >= binom[rrrBlock][k] {
		t.Fatalf("encodeBlock(%#x) = %d, not below C(63, %d) = %d", x, o, k, binom[rrrBlock][k])
	}
	var ones, nth uint64
	for j := range uint(rrrBlock) {
		if got := blockRank(k, o, j); got != ones {
			t.Fatalf("block %#x: blockRank(%d) = %d, want %d", x, j, got, ones)
		}
		bit := x>>j&1 == 1
		if got := blockBit(k, o, j); got != bit {
			t.Fatalf("block %#x: blockBit(%d) = %v, want %v", x, j, got, bit)
		}
		if bit {
			if got := blockSelect(k, o, nth); got != j {
				t.Fatalf("block %#x: blockSelect(%d) = %d, want %d", x, nth, got, j)
			}
			nth++
			ones++
		}
	}
	if got := blockRank(k, o, rrrBlock); got != ones {
		t.Fatalf("block %#x: blockRank(63) = %d, want %d", x, got, ones)
	}
}

func TestBlockCoding(t *testing.T) {
	const all = 1<<rrrBlock - 1
	for _, x := range []uint64{0, 1, 1 << 62, all, all - 1, all &^ (1 << 62), 0x5555555555555555 & all, 0x2aaaaaaaaaaaaaaa} {
		checkBlock(t, x)
	}
	r := rand.New(rand.NewPCG(4, 5))
	for range 5_000 {
		checkBlock(t, r.Uint64()&all)
		checkBlock(t, r.Uint64()&r.Uint64()&r.Uint64()&all) // sparse
		checkBlock(t, ^(r.Uint64()&r.Uint64()&r.Uint64())&all)
	}
}

// Within a class the offsets are distinct, so decoding is unambiguous.
func TestBlockOffsetsAreDistinct(t *testing.T) {
	r := rand.New(rand.NewPCG(6, 7))
	for _, k := range []uint{1, 2, 3, 31, 60, 62} {
		seen := map[uint64]uint64{}
		for range 20_000 {
			var x uint64
			for bits.OnesCount64(x) < int(k) {
				x |= 1 << r.UintN(rrrBlock)
			}
			o := encodeBlock(x, k)
			if prev, ok := seen[o]; ok && prev != x {
				t.Fatalf("class %d: blocks %#x and %#x share offset %d", k, prev, x, o)
			}
			seen[o] = x
		}
	}
}

func TestBlockAt(t *testing.T) {
	// 130 bits: the last block has 4 valid bits, and padding bits are set.
	words := []uint64{math.MaxUint64, math.MaxUint64, math.MaxUint64}
	for b, want := range []uint64{lowMask(63), lowMask(63), lowMask(4)} {
		if got := blockAt(words, 130, uint64(b)); got != want {
			t.Errorf("block %d = %#x, want %#x", b, got, want)
		}
	}
}

func TestSelect0AndNextZero(t *testing.T) {
	r := rand.New(rand.NewPCG(8, 9))
	for _, n := range []uint64{1, 64, 65, 511, 512, 513, 4096, 50_000} {
		for _, density := range []float64{0.01, 0.5, 0.99} {
			words := make([]uint64, wordsFor(n))
			var zeros []uint64
			for i := range n {
				if r.Float64() < density {
					words[i/wordBits] |= 1 << (i % wordBits)
				} else {
					zeros = append(zeros, i)
				}
			}
			v := NewRankSelectBitVector(words, n)
			if len(zeros) == 0 {
				continue
			}
			var samples []uint64
			var seen uint64
			for w, word := range v.words {
				valid := min(wordBits, n-uint64(w)*wordBits)
				c := valid - uint64(bits.OnesCount64(word))
				samples = appendSamples(samples, seen, c, uint64(w/superWords))
				seen += c
			}
			for k, want := range zeros {
				if got := select0(v, uint64(k), samples); got != want {
					t.Fatalf("n=%d density=%v: select0(%d) = %d, want %d", n, density, k, got, want)
				}
			}
			for from := uint64(0); from <= zeros[len(zeros)-1]; from++ {
				want := zeros[sort.Search(len(zeros), func(i int) bool { return zeros[i] >= from })]
				if got := nextZero(v, from); got != want {
					t.Fatalf("n=%d density=%v: nextZero(%d) = %d, want %d", n, density, from, got, want)
				}
			}
		}
	}
}

// The low-bit width follows floor(log2(n/m)), and the high bit vector has one
// bit per one and one per bucket.
func TestSparseShape(t *testing.T) {
	for _, c := range []struct {
		n, m uint64
		l    uint
	}{
		{100, 100, 0}, {100, 51, 0}, {100, 50, 1}, {100, 34, 1}, {100, 33, 1},
		{100, 25, 2}, {1000, 1, 9}, {1 << 20, 3, 18},
	} {
		words := make([]uint64, wordsFor(c.n))
		for i := range c.m {
			p := i * c.n / c.m
			words[p/wordBits] |= 1 << (p % wordBits)
		}
		v := NewSparseBitVector(words, c.n)
		if v.ones != c.m || v.l != c.l {
			t.Errorf("n=%d m=%d: ones=%d l=%d, want ones=%d l=%d", c.n, c.m, v.ones, v.l, c.m, c.l)
		}
		if want := c.m + (c.n-1)>>c.l + 1; v.high.n != want {
			t.Errorf("n=%d m=%d: high has %d bits, want %d", c.n, c.m, v.high.n, want)
		}
	}
}

func TestRRRIndexShape(t *testing.T) {
	for _, blocks := range []uint64{0, 1, 31, 32, 33, 64, 65} {
		n := blocks * rrrBlock
		v := NewRRRBitVector(make([]uint64, wordsFor(n)), n)
		if want := int(blocks/rrrSuper + 1); len(v.rankSamples) != want || len(v.offsetSamples) != want {
			t.Errorf("%d blocks: %d rank and %d offset samples, want %d",
				blocks, len(v.rankSamples), len(v.offsetSamples), want)
		}
		if len(v.offsets) != 0 {
			t.Errorf("%d all-zero blocks use %d offset words, want 0", blocks, len(v.offsets))
		}
	}
}
