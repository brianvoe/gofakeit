package gofakeit

import (
	"encoding/binary"
	"math/bits"
	"strings"
)

// nanoEncode turns a 32-byte public key into a Nano account string: nano_ followed by the key and its
// checksum in Nano's base32 alphabet. The checksum is the 5-byte Blake2b digest of the key, byte-reversed.
// The 296 bits are padded with 4 zero bits in front, giving 60 characters (the first one 1 or 3).
func nanoEncode(key [32]byte) string {
	sum := blake2b40(key[:])

	var raw [37]byte
	copy(raw[:32], key[:])
	for i := range 5 {
		raw[32+i] = sum[4-i]
	}

	var b strings.Builder
	b.Grow(len("nano_") + 60)
	b.WriteString("nano_")
	for i := range 60 {
		// Character i holds bits 5i-4 .. 5i of raw (bit 0 is the most significant bit of raw[0])
		v := 0
		for j := range 5 {
			pos := 5*i - 4 + j
			v <<= 1
			if pos >= 0 && raw[pos/8]&(0x80>>(pos%8)) != 0 {
				v |= 1
			}
		}
		b.WriteByte(nanoBase32[v])
	}
	return b.String()
}

var blake2bIV = [8]uint64{
	0x6a09e667f3bcc908, 0xbb67ae8584caa73b, 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1,
	0x510e527fade682d1, 0x9b05688c2b3e6c1f, 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179,
}

var blake2bSigma = [12][16]byte{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
	{11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4},
	{7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8},
	{9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13},
	{2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9},
	{12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11},
	{13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10},
	{6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5},
	{10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
}

// blake2b40 is unkeyed Blake2b (RFC 7693) with a 5-byte digest, for inputs of at most one 128-byte block,
// which is all a Nano checksum needs. It keeps the package free of dependencies.
func blake2b40(in []byte) [5]byte {
	if len(in) > 128 {
		panic("blake2b40: input longer than one block")
	}
	h := blake2bIV
	h[0] ^= 0x01010000 ^ 5 // digest length 5, no key, fanout 1, depth 1

	var block [128]byte
	copy(block[:], in)
	var m [16]uint64
	for i := range m {
		m[i] = binary.LittleEndian.Uint64(block[i*8:])
	}

	var v [16]uint64
	copy(v[:8], h[:])
	copy(v[8:], blake2bIV[:])
	v[12] ^= uint64(len(in)) // byte counter
	v[14] = ^v[14]           // last block

	g := func(a, b, c, d int, x, y uint64) {
		v[a] += v[b] + x
		v[d] = bits.RotateLeft64(v[d]^v[a], -32)
		v[c] += v[d]
		v[b] = bits.RotateLeft64(v[b]^v[c], -24)
		v[a] += v[b] + y
		v[d] = bits.RotateLeft64(v[d]^v[a], -16)
		v[c] += v[d]
		v[b] = bits.RotateLeft64(v[b]^v[c], -63)
	}
	for _, s := range blake2bSigma {
		g(0, 4, 8, 12, m[s[0]], m[s[1]])
		g(1, 5, 9, 13, m[s[2]], m[s[3]])
		g(2, 6, 10, 14, m[s[4]], m[s[5]])
		g(3, 7, 11, 15, m[s[6]], m[s[7]])
		g(0, 5, 10, 15, m[s[8]], m[s[9]])
		g(1, 6, 11, 12, m[s[10]], m[s[11]])
		g(2, 7, 8, 13, m[s[12]], m[s[13]])
		g(3, 4, 9, 14, m[s[14]], m[s[15]])
	}
	for i := range h {
		h[i] ^= v[i] ^ v[i+8]
	}

	var out [5]byte
	var full [8]byte
	binary.LittleEndian.PutUint64(full[:], h[0])
	copy(out[:], full[:5])
	return out
}
