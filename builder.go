package bitvector

// Builder collects set bits and builds immutable vectors.
// The zero value is an empty builder.
type Builder struct {
	words []uint64
	n     uint64
}

// NewBuilder returns a builder for n bits, all zero.
func NewBuilder(n uint64) *Builder {
	return &Builder{words: make([]uint64, wordsFor(n)), n: n}
}

// Len returns the number of bits.
func (b *Builder) Len() uint64 { return b.n }

// Set sets bit i to one. It panics if i >= Len().
func (b *Builder) Set(i uint64) {
	checkIndex(i, b.n)
	b.words[i/wordBits] |= 1 << (i % wordBits)
}

// BuildPlain returns a [PlainBitVector] snapshot of the current bits.
func (b *Builder) BuildPlain() *PlainBitVector {
	return NewPlainBitVector(b.clone(), b.n)
}

// BuildRank returns a [RankBitVector] snapshot of the current bits.
func (b *Builder) BuildRank() *RankBitVector {
	return NewRankBitVector(b.clone(), b.n)
}

// BuildRankSelect returns a [RankSelectBitVector] snapshot of the current bits.
func (b *Builder) BuildRankSelect() *RankSelectBitVector {
	return NewRankSelectBitVector(b.clone(), b.n)
}

// BuildSparse returns a [SparseBitVector] snapshot of the current bits.
func (b *Builder) BuildSparse() *SparseBitVector {
	return NewSparseBitVector(b.words, b.n)
}

// BuildRRR returns an [RRRBitVector] snapshot of the current bits.
func (b *Builder) BuildRRR() *RRRBitVector {
	return NewRRRBitVector(b.words, b.n)
}

func (b *Builder) clone() []uint64 { return append([]uint64(nil), b.words...) }
