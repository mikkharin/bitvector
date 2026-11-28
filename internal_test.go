package bitvector

import (
	"math"
	"math/bits"
	"math/rand/v2"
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
