package utils

import (
	"encoding/binary"

	"github.com/pauloavelar/go-tlv/tlv/internal/sizes"
)

func GetPadding(typeSize, valueSize int) []byte {
	padSize := MaxInt(0, typeSize-valueSize)
	return make([]byte, padSize, typeSize)
}

func GetPaddedUint64(byteOrder binary.ByteOrder, data []byte) uint64 {
	if len(data) > sizes.Uint64 {
		data = data[:sizes.Uint64]
	}
	var padded [sizes.Uint64]byte
	offset := sizes.Uint64 - len(data)
	if isLittleEndian(byteOrder) {
		offset = 0
	}
	copy(padded[offset:], data)
	return byteOrder.Uint64(padded[:])
}

func isLittleEndian(byteOrder binary.ByteOrder) bool {
	var value [2]byte
	value[0] = 1
	return byteOrder.Uint16(value[:]) == 1
}
