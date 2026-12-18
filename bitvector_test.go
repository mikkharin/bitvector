package bitvector_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/mikkharin/bitvector"
)

func TestEmpty(t *testing.T) {
	forEachImpl(t, func(t *testing.T, i impl) {
		v := i.new(nil, 0)
		check(t, v, nil)
		if got := v.Rank1(0); got != 0 {
			t.Errorf("Rank1(0) = %d, want 0", got)
		}
		mustPanic(t, "Access(0)", func() { v.Access(0) })
		mustPanic(t, "Rank1(1)", func() { v.Rank1(1) })
	})
}

func TestZeroValues(t *testing.T) {
	vs := map[string]bitvector.BitVector{
		"Plain":      &bitvector.PlainBitVector{},
		"Rank":       &bitvector.RankBitVector{},
		"RankSelect": &bitvector.RankSelectBitVector{},
		"Sparse":     &bitvector.SparseBitVector{},
		"RRR":        &bitvector.RRRBitVector{},
	}
	for name, v := range vs {
		t.Run(name, func(t *testing.T) { check(t, v, nil) })
	}
}

func TestSmallKnown(t *testing.T) {
	// 1 0 1 1 0 0 1 0 0 1
	m := model{true, false, true, true, false, false, true, false, false, true}
	forEachImpl(t, func(t *testing.T, i impl) {
		v := m.build(i)
		check(t, v, m)

		wantRank := []uint64{0, 1, 1, 2, 3, 3, 3, 4, 4, 4, 5}
		for end, want := range wantRank {
			if got := v.Rank1(uint64(end)); got != want {
				t.Errorf("Rank1(%d) = %d, want %d", end, got, want)
			}
		}
		wantSelect := []uint64{0, 2, 3, 6, 9}
		for k, want := range wantSelect {
			if got, ok := v.Select1(uint64(k)); !ok || got != want {
				t.Errorf("Select1(%d) = (%d, %v), want (%d, true)", k, got, ok, want)
			}
		}
		wantRank0 := []uint64{0, 0, 1, 1, 1, 2, 3, 3, 4, 5, 5}
		for end, want := range wantRank0 {
			if got := v.Rank0(uint64(end)); got != want {
				t.Errorf("Rank0(%d) = %d, want %d", end, got, want)
			}
		}
		wantSelect0 := []uint64{1, 4, 5, 7, 8}
		for k, want := range wantSelect0 {
			if got, ok := v.Select0(uint64(k)); !ok || got != want {
				t.Errorf("Select0(%d) = (%d, %v), want (%d, true)", k, got, ok, want)
			}
		}
		if got, ok := v.Select0(5); ok {
			t.Errorf("Select0(5) = (%d, true), want ok == false", got)
		}
		wantNext := []uint64{0, 2, 2, 3, 6, 6, 6, 9, 9, 9}
		wantPrev := []uint64{0, 0, 2, 3, 3, 3, 6, 6, 6, 9}
		for i := range wantNext {
			if got, ok := v.Next1(uint64(i)); !ok || got != wantNext[i] {
				t.Errorf("Next1(%d) = (%d, %v), want (%d, true)", i, got, ok, wantNext[i])
			}
			if got, ok := v.Prev1(uint64(i)); !ok || got != wantPrev[i] {
				t.Errorf("Prev1(%d) = (%d, %v), want (%d, true)", i, got, ok, wantPrev[i])
			}
		}
		if got, ok := v.Next1(10); ok {
			t.Errorf("Next1(10) = (%d, true), want ok == false", got)
		}
		if got, ok := v.Prev1(math.MaxUint64); !ok || got != 9 {
			t.Errorf("Prev1(MaxUint64) = (%d, %v), want (9, true)", got, ok)
		}
	})
}

func TestSingleBit(t *testing.T) {
	const n = 1100
	for _, pos := range []int{0, 1, 62, 63, 64, 65, 447, 448, 511, 512, 513, 1023, 1024, n - 1} {
		m := make(model, n)
		m[pos] = true
		forEachImpl(t, func(t *testing.T, i impl) { check(t, m.build(i), m) })
	}
}

func TestPatterns(t *testing.T) {
	patterns := map[string]func(i int) bool{
		"zeros":     func(int) bool { return false },
		"ones":      func(int) bool { return true },
		"alternate": func(i int) bool { return i%2 == 0 },
		"every3":    func(i int) bool { return i%3 == 0 },
		"every64":   func(i int) bool { return i%64 == 0 },
		"every511":  func(i int) bool { return i%511 == 0 },
		"lastOnly":  func(i int) bool { return i%4097 == 4096 },
		"blocks":    func(i int) bool { return i/100%2 == 0 },
	}
	for name, f := range patterns {
		for _, n := range sizes {
			m := patternModel(n, f)
			forEachImpl(t, func(t *testing.T, i impl) {
				t.Run(name, func(t *testing.T) { check(t, m.build(i), m) })
			})
		}
	}
}

func TestRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, density := range []float64{0.001, 0.01, 0.1, 0.5, 0.9, 0.999} {
		for _, n := range sizes {
			m := randomModel(r, n, density)
			forEachImpl(t, func(t *testing.T, i impl) { check(t, m.build(i), m) })
		}
	}
}

// Crosses several select samples and superblocks.
func TestLargeRandom(t *testing.T) {
	if testing.Short() {
		t.Skip("large vectors skipped in short mode")
	}
	r := rand.New(rand.NewPCG(3, 4))
	for _, density := range []float64{0.02, 0.5, 0.98} {
		m := randomModel(r, 40_000, density)
		forEachImpl(t, func(t *testing.T, i impl) { check(t, m.build(i), m) })
	}
}

func TestAllBreak(t *testing.T) {
	// 1 0 1 1 0 0 1 0 0 1
	m := model{true, false, true, true, false, false, true, false, false, true}
	forEachImpl(t, func(t *testing.T, i impl) {
		v := m.build(i)

		var got []uint64
		for pos := range bitvector.All1(v) {
			got = append(got, pos)
			if pos >= 3 {
				break
			}
		}
		if want := []uint64{0, 2, 3}; !slices.Equal(got, want) {
			t.Errorf("All1 broken at 3 = %v, want %v", got, want)
		}

		got = nil
		for pos := range bitvector.All0(v) {
			got = append(got, pos)
			if pos >= 4 {
				break
			}
		}
		if want := []uint64{1, 4}; !slices.Equal(got, want) {
			t.Errorf("All0 broken at 4 = %v, want %v", got, want)
		}
	})
}

// Many select samples for ones and, in SparseBitVector, for the zeros of its
// high bits; the linear-time PlainBitVector is left out.
func TestLargeCompressed(t *testing.T) {
	if testing.Short() {
		t.Skip("large vectors skipped in short mode")
	}
	r := rand.New(rand.NewPCG(13, 14))
	const n = 300_000
	models := map[string]model{
		"1%":   randomModel(r, n, 0.01),
		"0.1%": randomModel(r, n, 0.001),
		"99%":  randomModel(r, n, 0.99),
		// Runs make large Elias–Fano buckets and all-one and all-zero RRR blocks.
		"runs": patternModel(n, func(i int) bool { return i%20_000 < 700 || i/1000%7 == 3 }),
	}
	for name, m := range models {
		for _, i := range impls {
			if i.name == "Plain" {
				continue
			}
			t.Run(name+"/"+i.name, func(t *testing.T) { check(t, m.build(i), m) })
		}
	}
}

// A select sample spanning many superblocks.
func TestSparseWithLongGaps(t *testing.T) {
	n := 70_000
	m := make(model, n)
	for _, p := range []int{0, 1, 2, 30_000, 30_001, n - 1} {
		m[p] = true
	}
	// Dense cluster after the gap.
	for p := 50_000; p < 50_000+5_000; p++ {
		m[p] = true
	}
	forEachImpl(t, func(t *testing.T, i impl) { check(t, m.build(i), m) })
}

func TestRankSelectAreInverse(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	m := randomModel(r, 20_000, 0.3)
	forEachImpl(t, func(t *testing.T, i impl) {
		v := m.build(i)
		total := v.Rank1(v.Len())
		for k := uint64(0); k < total; k++ {
			pos, ok := v.Select1(k)
			if !ok {
				t.Fatalf("Select1(%d) not found, but Rank1(Len()) = %d", k, total)
			}
			if !v.Access(pos) {
				t.Fatalf("Access(Select1(%d) = %d) = false", k, pos)
			}
			if got := v.Rank1(pos); got != k {
				t.Fatalf("Rank1(Select1(%d) = %d) = %d, want %d", k, pos, got, k)
			}
			if got := v.Rank1(pos + 1); got != k+1 {
				t.Fatalf("Rank1(Select1(%d)+1) = %d, want %d", k, got, k+1)
			}
		}

		for k := uint64(0); k < v.Len()-total; k++ {
			pos, ok := v.Select0(k)
			if !ok {
				t.Fatalf("Select0(%d) not found, but Rank0(Len()) = %d", k, v.Len()-total)
			}
			if v.Access(pos) {
				t.Fatalf("Access(Select0(%d) = %d) = true", k, pos)
			}
			if got := v.Rank0(pos); got != k {
				t.Fatalf("Rank0(Select0(%d) = %d) = %d, want %d", k, pos, got, k)
			}
			if got := v.Rank0(pos + 1); got != k+1 {
				t.Fatalf("Rank0(Select0(%d)+1) = %d, want %d", k, got, k+1)
			}
		}
	})
}

func TestOutOfRangePanics(t *testing.T) {
	m := patternModel(130, func(i int) bool { return i%5 == 0 })
	forEachImpl(t, func(t *testing.T, i impl) {
		v := m.build(i)
		mustPanic(t, "Access(Len())", func() { v.Access(130) })
		mustPanic(t, "Access(MaxUint64)", func() { v.Access(math.MaxUint64) })
		mustPanic(t, "Rank1(Len()+1)", func() { v.Rank1(131) })
		mustPanic(t, "Rank1(MaxUint64)", func() { v.Rank1(math.MaxUint64) })
		mustPanic(t, "Rank0(Len()+1)", func() { v.Rank0(131) })
		mustPanic(t, "Rank0(MaxUint64)", func() { v.Rank0(math.MaxUint64) })
	})
}

// Rank1(Len()) when Len() is a multiple of the word and superblock sizes.
func TestRankAtLenOnBoundaries(t *testing.T) {
	for _, n := range []int{64, 512, 1024} {
		m := patternModel(n, func(i int) bool { return i%2 == 1 })
		forEachImpl(t, func(t *testing.T, i impl) {
			if got, want := m.build(i).Rank1(uint64(n)), uint64(n/2); got != want {
				t.Errorf("n=%d: Rank1(Len()) = %d, want %d", n, got, want)
			}
		})
	}
}

func TestConstructorMasksPaddingBits(t *testing.T) {
	// 70 valid bits; all padding bits are set.
	forEachImpl(t, func(t *testing.T, i impl) {
		words := []uint64{0, math.MaxUint64}
		v := i.new(words, 70)
		m := make(model, 70)
		for p := 64; p < 70; p++ {
			m[p] = true
		}
		check(t, v, m)
	})
}

func TestConstructorWordCountMismatchPanics(t *testing.T) {
	forEachImpl(t, func(t *testing.T, i impl) {
		mustPanic(t, "too few words", func() { i.new(make([]uint64, 1), 65) })
		mustPanic(t, "too many words", func() { i.new(make([]uint64, 3), 128) })
		mustPanic(t, "words for zero bits", func() { i.new(make([]uint64, 1), 0) })
	})
}

func TestBuilder(t *testing.T) {
	b := bitvector.NewBuilder(200)
	if got := b.Len(); got != 200 {
		t.Fatalf("Len() = %d, want 200", got)
	}
	m := make(model, 200)
	for _, p := range []int{0, 5, 63, 64, 128, 199} {
		b.Set(uint64(p))
		b.Set(uint64(p)) // idempotent
		m[p] = true
	}
	mustPanic(t, "Set(Len())", func() { b.Set(200) })

	plain, rank, rs := b.BuildPlain(), b.BuildRank(), b.BuildRankSelect()
	sparse, rrr := b.BuildSparse(), b.BuildRRR()
	check(t, plain, m)
	check(t, rank, m)
	check(t, rs, m)
	check(t, sparse, m)
	check(t, rrr, m)

	// Built vectors are snapshots.
	b.Set(1)
	check(t, plain, m)
	check(t, rank, m)
	check(t, rs, m)
	check(t, sparse, m)
	check(t, rrr, m)
	if !b.BuildPlain().Access(1) || !b.BuildSparse().Access(1) || !b.BuildRRR().Access(1) {
		t.Error("new vector does not see bit set after earlier Build")
	}
}

func TestBuilderEmptyAndZeroValue(t *testing.T) {
	for name, b := range map[string]*bitvector.Builder{
		"NewBuilder(0)": bitvector.NewBuilder(0),
		"zero value":    {},
	} {
		t.Run(name, func(t *testing.T) {
			check(t, b.BuildPlain(), nil)
			check(t, b.BuildRank(), nil)
			check(t, b.BuildRankSelect(), nil)
			check(t, b.BuildSparse(), nil)
			check(t, b.BuildRRR(), nil)
			mustPanic(t, "Set(0)", func() { b.Set(0) })
		})
	}
}

func TestOnes(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for _, n := range sizes {
		m := randomModel(r, n, 0.4)
		want := m.rank1(uint64(n))
		for name, got := range map[string]uint64{
			"Plain":      bitvector.NewPlainBitVector(m.words(), uint64(n)).Ones(),
			"Rank":       bitvector.NewRankBitVector(m.words(), uint64(n)).Ones(),
			"RankSelect": bitvector.NewRankSelectBitVector(m.words(), uint64(n)).Ones(),
			"Sparse":     bitvector.NewSparseBitVector(m.words(), uint64(n)).Ones(),
			"RRR":        bitvector.NewRRRBitVector(m.words(), uint64(n)).Ones(),
		} {
			if got != want {
				t.Errorf("n=%d %s: Ones() = %d, want %d", n, name, got, want)
			}
		}
	}
}

// The compressed vectors leave their input alone, so it can be reused.
func TestCompressedConstructorsDoNotModifyWords(t *testing.T) {
	for name, build := range map[string]func([]uint64, uint64) bitvector.BitVector{
		"Sparse": func(w []uint64, n uint64) bitvector.BitVector { return bitvector.NewSparseBitVector(w, n) },
		"RRR":    func(w []uint64, n uint64) bitvector.BitVector { return bitvector.NewRRRBitVector(w, n) },
	} {
		t.Run(name, func(t *testing.T) {
			words := []uint64{0xdeadbeefdeadbeef, math.MaxUint64}
			want := append([]uint64(nil), words...)
			build(words, 70)
			for w := range words {
				if words[w] != want[w] {
					t.Fatalf("words[%d] = %#x, want %#x", w, words[w], want[w])
				}
			}
		})
	}
}

// Rare or common ones shrink the compressed vectors well below the raw bits;
// random half-full vectors do not shrink.
func TestCompressedSizes(t *testing.T) {
	const n = 1 << 20
	const raw = n / 8
	r := rand.New(rand.NewPCG(11, 12))
	sparse := randomModel(r, n, 0.002)
	dense := randomModel(r, n, 0.998)
	half := randomModel(r, n, 0.5)

	ratio := func(bytes int) float64 { return float64(bytes) / raw }

	// Measured: about 0.024, 0.17, 0.17, and 1.12 times the raw size.
	for _, c := range []struct {
		name  string
		got   float64
		limit float64
	}{
		{"Sparse on sparse", ratio(bitvector.NewSparseBitVector(sparse.words(), n).SizeInBytes()), 0.05},
		{"RRR on sparse", ratio(bitvector.NewRRRBitVector(sparse.words(), n).SizeInBytes()), 0.25},
		{"RRR on dense", ratio(bitvector.NewRRRBitVector(dense.words(), n).SizeInBytes()), 0.25},
		{"RRR on half-full", ratio(bitvector.NewRRRBitVector(half.words(), n).SizeInBytes()), 1.25},
	} {
		if c.got > c.limit {
			t.Errorf("%s: %.3f times the raw size, want at most %.2f", c.name, c.got, c.limit)
		}
	}
}

func TestSizeInBytes(t *testing.T) {
	const n = 1 << 20
	m := patternModel(n, func(i int) bool { return i%3 == 0 })
	plain := bitvector.NewPlainBitVector(m.words(), n).SizeInBytes()
	rank := bitvector.NewRankBitVector(m.words(), n).SizeInBytes()
	rs := bitvector.NewRankSelectBitVector(m.words(), n).SizeInBytes()

	if plain < n/8 {
		t.Errorf("plain = %d bytes, less than the %d bytes of raw bits", plain, n/8)
	}
	if plain >= rs || rs >= rank {
		t.Errorf("want plain < rank-select < rank, got %d, %d, %d", plain, rs, rank)
	}
}

func TestConcurrentReads(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 10))
	m := randomModel(r, 10_000, 0.5)
	forEachImpl(t, func(t *testing.T, i impl) {
		v := m.build(i)
		var wg sync.WaitGroup
		for g := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for p := uint64(g); p < v.Len(); p += 4 {
					if v.Access(p) != m[p] || v.Rank1(p) != m.rank1(p) {
						t.Errorf("concurrent read mismatch at %d", p)
						return
					}
				}
			}()
		}
		wg.Wait()
	})
}

func mustPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	f()
}
