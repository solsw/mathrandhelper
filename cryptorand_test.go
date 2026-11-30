package mathrandhelper

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"
)

func TestCryptoRandSourceUint64(t *testing.T) {
	input := []byte{
		0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef,
		0xfe, 0xdc, 0xba, 0x98, 0x76, 0x54, 0x32, 0x10,
	}
	source := cryptoRandSource{reader: iotest.OneByteReader(bytes.NewReader(input))}
	for i, want := range []uint64{0x0123456789abcdef, 0xfedcba9876543210} {
		if got := source.Uint64(); got != want {
			t.Fatalf("draw %d = %#016x, want %#016x", i, got, want)
		}
	}
}

func TestCryptoRandSourceShortRead(t *testing.T) {
	source := cryptoRandSource{reader: bytes.NewReader([]byte{0xff})}
	defer func() {
		if got := recover(); got != io.ErrUnexpectedEOF {
			t.Errorf("panic = %v, want %v", got, io.ErrUnexpectedEOF)
		}
	}()
	source.Uint64()
}

func TestNewCryptoRandUint64Allocations(t *testing.T) {
	r := NewCryptoRand()
	if got := testing.AllocsPerRun(100, func() { r.Uint64() }); got != 0 {
		t.Errorf("allocations per buffered draw = %v, want 0", got)
	}
}
