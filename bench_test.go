package bitvector_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/mikkharin/bitvector"
)

const benchBits = 1 << 24

// benchWords returns random words: "dense" has ~1/2 ones, "sparse" ~1/16 and
// "rare" ~1/1024.
func benchWords(r *rand.Rand, density string) []uint64 {
	w := make([]uint64, benchBits/64)
	for i := range w {
		switch density {
		case "dense":
			w[i] = r.Uint64()
		case "sparse":
			w[i] = r.Uint64() & r.Uint64() & r.Uint64() & r.Uint64()
		case "rare":
			// Each of the 64 bits survives ten halvings with probability 1/1024.
			x := r.Uint64()
			for range 9 {
				x &= r.Uint64()
			}
			w[i] = x
		}
	}
	return w
}

func BenchmarkRank1(b *testing.B) {
	for _, density := range []string{"dense", "sparse", "rare"} {
		words := benchWords(rand.New(rand.NewPCG(1, 2)), density)
		for _, i := range impls {
			if i.name == "Plain" {
				continue // linear scans are not comparable at this size
			}
			v := i.new(append([]uint64(nil), words...), benchBits)
			b.Run(fmt.Sprintf("%s/%s", density, i.name), func(b *testing.B) {
				r := rand.New(rand.NewPCG(3, 4))
				var sink uint64
				for range b.N {
					sink += v.Rank1(r.Uint64N(benchBits + 1))
				}
				_ = sink
			})
		}
	}
}

func BenchmarkSelect1(b *testing.B) {
	for _, density := range []string{"dense", "sparse", "rare"} {
		words := benchWords(rand.New(rand.NewPCG(1, 2)), density)
		for _, i := range impls {
			if i.name == "Plain" {
				continue // linear scans are not comparable at this size
			}
			v := i.new(append([]uint64(nil), words...), benchBits)
			ones := v.Rank1(benchBits)
			b.Run(fmt.Sprintf("%s/%s", density, i.name), func(b *testing.B) {
				r := rand.New(rand.NewPCG(3, 4))
				var sink uint64
				for range b.N {
					pos, _ := v.Select1(r.Uint64N(ones))
					sink += pos
				}
				_ = sink
			})
		}
	}
}

func BenchmarkAccess(b *testing.B) {
	words := benchWords(rand.New(rand.NewPCG(1, 2)), "dense")
	v := bitvector.NewPlainBitVector(words, benchBits)
	r := rand.New(rand.NewPCG(3, 4))
	var sink int
	for range b.N {
		if v.Access(r.Uint64N(benchBits)) {
			sink++
		}
	}
	_ = sink
}

func BenchmarkBuildRankSelect(b *testing.B) {
	words := benchWords(rand.New(rand.NewPCG(1, 2)), "dense")
	b.SetBytes(int64(len(words)) * 8)
	for range b.N {
		bitvector.NewRankSelectBitVector(append([]uint64(nil), words...), benchBits)
	}
}

func BenchmarkSelect0(b *testing.B) {
	for _, density := range []string{"dense", "sparse", "rare"} {
		words := benchWords(rand.New(rand.NewPCG(1, 2)), density)
		for _, i := range impls {
			if i.name == "Plain" {
				continue // linear scans are not comparable at this size
			}
			v := i.new(append([]uint64(nil), words...), benchBits)
			zeros := benchBits - v.Rank1(benchBits)
			b.Run(fmt.Sprintf("%s/%s", density, i.name), func(b *testing.B) {
				r := rand.New(rand.NewPCG(3, 4))
				var sink uint64
				for range b.N {
					pos, _ := v.Select0(r.Uint64N(zeros))
					sink += pos
				}
				_ = sink
			})
		}
	}
}

func BenchmarkNext1(b *testing.B) {
	for _, density := range []string{"dense", "sparse", "rare"} {
		words := benchWords(rand.New(rand.NewPCG(1, 2)), density)
		for _, i := range impls {
			if i.name == "Plain" {
				continue // linear scans are not comparable at this size
			}
			v := i.new(append([]uint64(nil), words...), benchBits)
			b.Run(fmt.Sprintf("%s/%s", density, i.name), func(b *testing.B) {
				r := rand.New(rand.NewPCG(3, 4))
				var sink uint64
				for range b.N {
					pos, _ := v.Next1(r.Uint64N(benchBits))
					sink += pos
				}
				_ = sink
			})
		}
	}
}
