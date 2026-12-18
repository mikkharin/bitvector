package bitvector_test

import (
	"fmt"

	"github.com/mikkharin/bitvector"
)

func Example() {
	b := bitvector.NewBuilder(10)
	for _, i := range []uint64{0, 2, 3, 6, 9} {
		b.Set(i)
	}
	v := b.BuildRankSelect() // bits: 1011001001

	fmt.Println(v.Len())
	fmt.Println(v.Access(3), v.Access(4))
	fmt.Println(v.Rank1(4)) // ones in [0, 4)

	pos, ok := v.Select1(3) // the fourth one
	fmt.Println(pos, ok)
	_, ok = v.Select1(5)
	fmt.Println(ok)

	fmt.Println(v.Rank0(4)) // zeros in [0, 4)
	pos, ok = v.Select0(0)  // the first zero
	fmt.Println(pos, ok)

	pos, ok = v.Next1(4) // the first one at or after 4
	fmt.Println(pos, ok)
	pos, ok = v.Prev1(5) // the last one at or before 5
	fmt.Println(pos, ok)
	// Output:
	// 10
	// true false
	// 3
	// 6 true
	// false
	// 1
	// 1 true
	// 6 true
	// 3 true
}

func ExampleAll1() {
	b := bitvector.NewBuilder(10)
	for _, i := range []uint64{0, 2, 3, 6, 9} {
		b.Set(i)
	}
	v := b.BuildRankSelect() // bits: 1011001001

	for pos := range bitvector.All1(v) {
		fmt.Println(pos)
	}
	for pos := range bitvector.All0(v) {
		if pos > 4 {
			break
		}
		fmt.Println(pos)
	}
	// Output:
	// 0
	// 2
	// 3
	// 6
	// 9
	// 1
	// 4
}

func ExampleNewRankSelectBitVector() {
	// Bit i is bit i%64 of words[i/64].
	words := []uint64{0b1011, 1 << 5} // ones at 0, 1, 3 and 64+5
	v := bitvector.NewRankSelectBitVector(words, 100)

	fmt.Println(v.Rank1(v.Len()))
	fmt.Println(v.Select1(3))
	// Output:
	// 4
	// 69 true
}

// All implementations satisfy BitVector.
func ExampleBitVector() {
	words := []uint64{0xF0F0}
	for _, v := range []bitvector.BitVector{
		bitvector.NewPlainBitVector(append([]uint64(nil), words...), 16),
		bitvector.NewRankBitVector(append([]uint64(nil), words...), 16),
		bitvector.NewRankSelectBitVector(append([]uint64(nil), words...), 16),
		bitvector.NewSparseBitVector(words, 16),
		bitvector.NewRRRBitVector(words, 16),
	} {
		pos, _ := v.Select1(5)
		zero, _ := v.Select0(5)
		fmt.Println(v.Rank1(12), pos, v.Rank0(12), zero)
	}
	// Output:
	// 4 13 8 9
	// 4 13 8 9
	// 4 13 8 9
	// 4 13 8 9
	// 4 13 8 9
}
