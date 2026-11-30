package mathrandhelper

import (
	"bufio"
	cryptorand "crypto/rand"
	"encoding/binary"
	"io"
	mathrandv2 "math/rand/v2"
)

// NewCryptoRand returns [math/rand/v2/Rand] instance backed by [crypto/rand].
func NewCryptoRand() *mathrandv2.Rand {
	crs := &cryptoRandSource{reader: bufio.NewReader(cryptorand.Reader)}
	return mathrandv2.New(crs)
}

// cryptoRandSource implements the [math/rand/v2/Source] interface.
type cryptoRandSource struct {
	// inspired by github.com/andrew-d/csmrand
	reader io.Reader
	buf    [8]byte
}

// Uint64 implements the [math/rand/v2/Source.Uint64] method.
func (s *cryptoRandSource) Uint64() uint64 {
	if _, err := io.ReadFull(s.reader, s.buf[:]); err != nil {
		// crypto/rand.Reader is documented never to fail on supported
		// platforms, and Source.Uint64 cannot report an error, so panic
		// rather than silently returning a non-random value.
		panic(err)
	}
	return binary.BigEndian.Uint64(s.buf[:])
}
