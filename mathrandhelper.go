package mathrandhelper

import (
	"encoding/binary"
	"math/rand/v2"
)

// RandomBuf fills 'buf' with random bytes.
func RandomBuf(buf []byte) {
	fillRandomBuf(buf, rand.Uint64)
}

func fillRandomBuf(buf []byte, nextUint64 func() uint64) {
	for len(buf) >= 8 {
		binary.NativeEndian.PutUint64(buf, nextUint64())
		buf = buf[8:]
	}
	if len(buf) > 0 {
		var tail [8]byte
		binary.NativeEndian.PutUint64(tail[:], nextUint64())
		copy(buf, tail[:])
	}
}
