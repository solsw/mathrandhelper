package mathrandhelper

import (
	"bytes"
	"strconv"
	"testing"
)

func TestRandomBufNil(t *testing.T) {
	RandomBuf(nil)
}

func TestFillRandomBuf(t *testing.T) {
	// Each draw supplies eight copies of the next byte, on either endianness.
	const firstWord = uint64(0x0101010101010101)
	for _, size := range []int{0, 1, 7, 8, 9, 16, 18} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			const guard = 0xa5
			storage := bytes.Repeat([]byte{guard}, size+2)
			var word uint64
			fillRandomBuf(storage[1:1+size], func() uint64 {
				word += firstWord
				return word
			})

			want := []byte{1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3}
			if got := storage[1 : 1+size]; !bytes.Equal(got, want[:size]) {
				t.Errorf("filled bytes = %x, want %x", got, want[:size])
			}
			if storage[0] != guard || storage[size+1] != guard {
				t.Errorf("wrote outside the slice: %x", storage)
			}
		})
	}
}
