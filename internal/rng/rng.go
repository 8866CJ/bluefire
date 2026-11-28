// Package rng is Bluefire's only source of randomness. Everything that is
// "random" on an image is derived from the seed through a named stream, so the
// same scenario and seed always produce the same image.
package rng

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strconv"
)

// Source hands out independent named streams for one seed.
type Source struct{ key []byte }

func New(seed int64) *Source {
	h := sha256.Sum256([]byte("bluefire-seed-v1:" + strconv.FormatInt(seed, 10)))
	return &Source{key: h[:]}
}

// Stream returns the stream with the given name. Asking twice for the same
// name returns two streams that produce the same sequence.
func (s *Source) Stream(name string) *Stream {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(name))
	return &Stream{key: m.Sum(nil)}
}

// Stream is a deterministic byte generator (HMAC-SHA256 in counter mode).
type Stream struct {
	key []byte
	ctr uint64
	buf []byte
}

func (r *Stream) Bytes(n int) []byte {
	for len(r.buf) < n {
		var c [8]byte
		binary.BigEndian.PutUint64(c[:], r.ctr)
		r.ctr++
		m := hmac.New(sha256.New, r.key)
		m.Write(c[:])
		r.buf = append(r.buf, m.Sum(nil)...)
	}
	out := r.buf[:n:n]
	r.buf = r.buf[n:]
	return out
}

func (r *Stream) Uint64() uint64 { return binary.BigEndian.Uint64(r.Bytes(8)) }

// Intn returns a uniform value in [0,n). n must be > 0.
func (r *Stream) Intn(n int) int {
	if n <= 1 {
		return 0
	}
	max := ^uint64(0) - (^uint64(0) % uint64(n))
	for {
		if v := r.Uint64(); v < max {
			return int(v % uint64(n))
		}
	}
}

// Range returns a uniform value in [lo,hi].
func (r *Stream) Range(lo, hi int) int { return lo + r.Intn(hi-lo+1) }

func (r *Stream) Hex(nBytes int) string { return hex.EncodeToString(r.Bytes(nBytes)) }

// From returns n characters drawn from alphabet.
func (r *Stream) From(alphabet string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(b)
}

// Perm returns a permutation of 0..n-1 (Fisher-Yates).
func (r *Stream) Perm(n int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		p[i], p[j] = p[j], p[i]
	}
	return p
}

func Pick[T any](r *Stream, xs []T) T { return xs[r.Intn(len(xs))] }
