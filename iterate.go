package bitvector

import "iter"

// All1 returns an iterator over the positions of the one bits of v, in
// increasing order. Stopping the range early (e.g. with break) stops the
// scan. It costs the same as a chain of Next1 calls walking the whole
// vector: amortized O(n/64) for PlainBitVector, and about one Select1 per
// one found for the other types.
func All1(v BitVector) iter.Seq[uint64] {
	return func(yield func(uint64) bool) {
		for pos, ok := v.Next1(0); ok; pos, ok = v.Next1(pos + 1) {
			if !yield(pos) {
				return
			}
		}
	}
}

// All0 returns an iterator over the positions of the zero bits of v, in
// increasing order. Stopping the range early (e.g. with break) stops the
// scan. There is no Next0, so it walks the gaps between ones with Next1:
// the same cost as All1, plus one step per zero found.
func All0(v BitVector) iter.Seq[uint64] {
	return func(yield func(uint64) bool) {
		n := v.Len()
		pos := uint64(0)
		for pos < n {
			// next is the position right after the current run of zeros:
			// either the next one, or n if there are no more ones.
			next, ok := v.Next1(pos)
			if !ok {
				next = n
			}
			for ; pos < next; pos++ {
				if !yield(pos) {
					return
				}
			}
			pos++ // step past the one at next, if there was one
		}
	}
}
