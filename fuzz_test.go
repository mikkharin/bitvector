package bitvector_test

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// modelFromBytes reads data as little-endian bits, repeated rep%64+1 times and
// trimmed by trim%8 bits. Repetition lets small inputs span many superblocks.
func modelFromBytes(data []byte, rep, trim uint8) model {
	if len(data) == 0 {
		return nil
	}
	data = bytes.Repeat(data, int(rep%64)+1)
	n := len(data)*8 - int(trim%8)
	m := make(model, n)
	for i := range m {
		m[i] = data[i/8]>>(i%8)&1 == 1
	}
	return m
}

func FuzzBitVector(f *testing.F) {
	f.Add([]byte{}, uint8(0), uint8(0))
	f.Add([]byte{0xff}, uint8(0), uint8(3))
	f.Add([]byte{0x01}, uint8(63), uint8(0))
	f.Add([]byte{0xaa, 0x55, 0x00, 0xff, 0x0f, 0xf0, 0x01, 0x80}, uint8(9), uint8(5))
	f.Add(binary.LittleEndian.AppendUint64(nil, 1<<63), uint8(40), uint8(1))
	f.Add(bytes.Repeat([]byte{0xff}, 64), uint8(63), uint8(7))

	f.Fuzz(func(t *testing.T, data []byte, rep, trim uint8) {
		m := modelFromBytes(data, rep, trim)
		for _, i := range impls {
			t.Run(i.name, func(t *testing.T) { check(t, m.build(i), m) })
		}
	})
}

// FuzzImplementationsAgree compares implementations with each other, no model.
func FuzzImplementationsAgree(f *testing.F) {
	f.Add([]byte{0x12, 0x34, 0x56, 0x78}, uint8(60), uint64(100), uint64(7))
	f.Add([]byte{0x00, 0x00, 0x00, 0x80}, uint8(63), uint64(5000), uint64(0))

	f.Fuzz(func(t *testing.T, data []byte, rep uint8, p, k uint64) {
		m := modelFromBytes(data, rep, 0)
		n := uint64(len(m))
		type answer struct {
			rank, rank0 uint64
			pos, pos0   uint64
			ok, ok0     bool
			next, prev  uint64
			okn, okp    bool
			bit         bool
		}
		vs := make([]answer, len(impls))
		for j, i := range impls {
			v := m.build(i)
			vs[j].rank = v.Rank1(p % (n + 1))
			vs[j].rank0 = v.Rank0(p % (n + 1))
			vs[j].pos, vs[j].ok = v.Select1(k)
			vs[j].pos0, vs[j].ok0 = v.Select0(k)
			vs[j].next, vs[j].okn = v.Next1(p % (n + 1))
			vs[j].prev, vs[j].okp = v.Prev1(p % (n + 1))
			if n > 0 {
				vs[j].bit = v.Access(p % n)
			}
		}
		for j, v := range vs[1:] {
			if v != vs[0] {
				t.Fatalf("%s = %+v disagrees with %s = %+v (n=%d p=%d k=%d)",
					impls[j+1].name, v, impls[0].name, vs[0], n, p, k)
			}
		}
	})
}
