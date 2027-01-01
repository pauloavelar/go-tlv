package utils

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestGetPadding(t *testing.T) {
	padding := GetPadding(4, 2)

	if want := []byte{0, 0}; !bytes.Equal(padding, want) {
		t.Errorf("GetPadding(4, 2) = %v, want %v", padding, want)
	}
}

func TestGetPaddedUint64(t *testing.T) {
	value := GetPaddedUint64(binary.BigEndian, false, []byte{0x01, 0x23, 0x45})

	if value != 0x12345 {
		t.Errorf("GetPaddedUint64() = %#x, want %#x", value, uint64(0x12345))
	}
}

func TestGetPaddedUint64_LittleEndian(t *testing.T) {
	value := GetPaddedUint64(binary.LittleEndian, true, []byte{0x45, 0x23, 0x01})

	if value != 0x012345 {
		t.Errorf("GetPaddedUint64() = %#x, want %#x", value, uint64(0x012345))
	}
}
