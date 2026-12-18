package bitvector_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mikkharin/bitvector"
)

type impl struct {
	name string
	new  func(words []uint64, n uint64) bitvector.BitVector
}

var impls = []impl{
	{"Plain", func(w []uint64, n uint64) bitvector.BitVector { return bitvector.NewPlainBitVector(w, n) }},
	{"Rank", func(w []uint64, n uint64) bitvector.BitVector { return bitvector.NewRankBitVector(w, n) }},
	{"RankSelect", func(w []uint64, n uint64) bitvector.BitVector { return bitvector.NewRankSelectBitVector(w, n) }},
	{"Sparse", func(w []uint64, n uint64) bitvector.BitVector { return bitvector.NewSparseBitVector(w, n) }},
	{"RRR", func(w []uint64, n uint64) bitvector.BitVector { return bitvector.NewRRRBitVector(w, n) }},
}

func forEachImpl(t *testing.T, fn func(t *testing.T, i impl)) {
	t.Helper()
	for _, i := range impls {
		t.Run(i.name, func(t *testing.T) { fn(t, i) })
	}
}

// model is the reference implementation: one bool per bit.
type model []bool

func (m model) rank1(end uint64) uint64 {
	var r uint64
	for _, b := range m[:end] {
		if b {
			r++
		}
	}
	return r
}

func (m model) positions() []uint64 {
	var p []uint64
	for i, b := range m {
		if b {
			p = append(p, uint64(i))
		}
	}
	return p
}

func (m model) zeroPositions() []uint64 {
	var p []uint64
	for i, b := range m {
		if !b {
			p = append(p, uint64(i))
		}
	}
	return p
}

func (m model) words() []uint64 {
	w := make([]uint64, (len(m)+63)/64)
	for i, b := range m {
		if b {
			w[i/64] |= 1 << (i % 64)
		}
	}
	return w
}

func (m model) build(i impl) bitvector.BitVector {
	return i.new(m.words(), uint64(len(m)))
}

// next1 returns the first one at or after i; prev1 the last one at or before
// i, with i clamped to the last bit.
func (m model) next1(i uint64) (uint64, bool) {
	for ; i < uint64(len(m)); i++ {
		if m[i] {
			return i, true
		}
	}
	return 0, false
}

func (m model) prev1(i uint64) (uint64, bool) {
	if len(m) == 0 {
		return 0, false
	}
	for i = min(i, uint64(len(m)-1)); ; i-- {
		if m[i] {
			return i, true
		}
		if i == 0 {
			return 0, false
		}
	}
}

// check compares every operation of v against m.
func check(t *testing.T, v bitvector.BitVector, m model) {
	t.Helper()
	n := uint64(len(m))
	if got := v.Len(); got != n {
		t.Fatalf("Len() = %d, want %d", got, n)
	}

	var ones uint64
	for i := uint64(0); i < n; i++ {
		if got := v.Access(i); got != m[i] {
			t.Fatalf("Access(%d) = %v, want %v", i, got, m[i])
		}
		if got := v.Rank1(i); got != ones {
			t.Fatalf("Rank1(%d) = %d, want %d", i, got, ones)
		}
		if got := v.Rank0(i); got != i-ones {
			t.Fatalf("Rank0(%d) = %d, want %d", i, got, i-ones)
		}
		if m[i] {
			ones++
		}
	}
	if got := v.Rank1(n); got != ones {
		t.Fatalf("Rank1(Len()) = %d, want %d", got, ones)
	}
	if got := v.Rank0(n); got != n-ones {
		t.Fatalf("Rank0(Len()) = %d, want %d", got, n-ones)
	}

	for k, want := range m.positions() {
		got, ok := v.Select1(uint64(k))
		if !ok || got != want {
			t.Fatalf("Select1(%d) = (%d, %v), want (%d, true)", k, got, ok, want)
		}
	}
	for _, k := range []uint64{ones, ones + 1, ones + 1000, ^uint64(0)} {
		if got, ok := v.Select1(k); ok {
			t.Fatalf("Select1(%d) = (%d, true), want ok == false (only %d ones)", k, got, ones)
		}
	}

	for k, want := range m.zeroPositions() {
		got, ok := v.Select0(uint64(k))
		if !ok || got != want {
			t.Fatalf("Select0(%d) = (%d, %v), want (%d, true)", k, got, ok, want)
		}
	}
	zeros := n - ones
	for _, k := range []uint64{zeros, zeros + 1, zeros + 1000, ^uint64(0)} {
		if got, ok := v.Select0(k); ok {
			t.Fatalf("Select0(%d) = (%d, true), want ok == false (only %d zeros)", k, got, zeros)
		}
	}

	for _, i := range append(positionsTo(n+1), n+63, n+1000, ^uint64(0)) {
		wantPos, wantOK := m.next1(i)
		if got, ok := v.Next1(i); ok != wantOK || got != wantPos {
			t.Fatalf("Next1(%d) = (%d, %v), want (%d, %v)", i, got, ok, wantPos, wantOK)
		}
		wantPos, wantOK = m.prev1(i)
		if got, ok := v.Prev1(i); ok != wantOK || got != wantPos {
			t.Fatalf("Prev1(%d) = (%d, %v), want (%d, %v)", i, got, ok, wantPos, wantOK)
		}
	}

	if got, want := slices.Collect(bitvector.All1(v)), m.positions(); !slices.Equal(got, want) {
		t.Fatalf("All1 = %v, want %v", got, want)
	}
	if got, want := slices.Collect(bitvector.All0(v)), m.zeroPositions(); !slices.Equal(got, want) {
		t.Fatalf("All0 = %v, want %v", got, want)
	}
}

// sizes straddle word, superblock and select-sample boundaries, and the
// 63-bit blocks and 32-block samples of RRRBitVector.
var sizes = []int{
	0, 1, 2, 62, 63, 64, 65, 125, 126, 127, 128, 129, 511, 512, 513, 1023, 1024, 1025,
	2015, 2016, 2017, 4031, 4032, 4033, 4095, 4096, 4097,
}

func randomModel(r *rand.Rand, n int, density float64) model {
	m := make(model, n)
	for i := range m {
		m[i] = r.Float64() < density
	}
	return m
}

func patternModel(n int, f func(i int) bool) model {
	m := make(model, n)
	for i := range m {
		m[i] = f(i)
	}
	return m
}

// positionsTo returns 0, 1, ..., n-1.
func positionsTo(n uint64) []uint64 {
	p := make([]uint64, n)
	for i := range p {
		p[i] = uint64(i)
	}
	return p
}
