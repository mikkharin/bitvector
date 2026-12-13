package bitvector

// readBits returns the width-bit field starting at bit pos of words.
// width must be less than 64.
func readBits(words []uint64, pos uint64, width uint) uint64 {
	if width == 0 {
		return 0
	}
	i, off := pos/wordBits, uint(pos%wordBits)
	v := words[i] >> off
	if off+width > wordBits {
		v |= words[i+1] << (wordBits - off)
	}
	return v & lowMask(uint64(width))
}

// writeBits ORs the width-bit value v into the zeroed field starting at bit
// pos of words. width must be less than 64 and v must fit in width bits.
func writeBits(words []uint64, pos uint64, width uint, v uint64) {
	if width == 0 {
		return
	}
	i, off := pos/wordBits, uint(pos%wordBits)
	words[i] |= v << off
	if off+width > wordBits {
		words[i+1] |= v >> (wordBits - off)
	}
}

// maskedWord returns words[w] with the padding bits of the last word cleared,
// so callers can read words they do not own without modifying them.
func maskedWord(words []uint64, n uint64, w int) uint64 {
	x := words[w]
	if off := n % wordBits; off != 0 && w == len(words)-1 {
		x &= lowMask(off)
	}
	return x
}

// appendSamples extends samples, the superblocks holding every
// selectSampleRate-th item, with those in a unit of c items that starts after
// `before` items and lies in superblock sb.
func appendSamples(samples []uint64, before, c, sb uint64) []uint64 {
	for uint64(len(samples))*selectSampleRate < before+c {
		samples = append(samples, sb)
	}
	return samples
}

// sampleRange returns the superblocks that bracket the k-th item, given the
// samples of every selectSampleRate-th item and the last superblock.
func sampleRange(samples []uint64, k, last uint64) (lo, hi uint64) {
	j := k / selectSampleRate
	lo, hi = samples[j], last
	if j+1 < uint64(len(samples)) {
		hi = samples[j+1]
	}
	return lo, hi
}

// lastAtMost returns the last index s in lo..hi with counts[s] <= k, given
// that counts is non-decreasing and counts[lo] <= k.
func lastAtMost(counts []uint64, k, lo, hi uint64) uint64 {
	for lo < hi {
		mid := lo + (hi-lo+1)/2
		if counts[mid] <= k {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// lastAtMostFunc is like lastAtMost for counts given as a function, such as
// the number of zeros before a unit, which is not stored.
func lastAtMostFunc(count func(s uint64) uint64, k, lo, hi uint64) uint64 {
	for lo < hi {
		mid := lo + (hi-lo+1)/2
		if count(mid) <= k {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}
