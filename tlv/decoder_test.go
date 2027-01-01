package tlv

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestMustCreateDecoder_WhenTheSizesAreInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustCreateDecoder did not panic for invalid sizes")
		}
	}()

	_ = MustCreateDecoder(0, 0, binary.BigEndian)
}

func TestCreateDecoder_WhenTheTagSizeIsTooSmall(t *testing.T) {
	d, err := CreateDecoder(0, 2, binary.BigEndian)

	if d != nil {
		t.Errorf("decoder = %#v, want nil", d)
	}
	if err == nil || !strings.Contains(err.Error(), "tag size") {
		t.Errorf("error = %v, want an error containing %q", err, "tag size")
	}
}

func TestCreateDecoder_WhenTheTagSizeIsTooBig(t *testing.T) {
	d, err := CreateDecoder(10, 2, binary.BigEndian)

	if d != nil {
		t.Errorf("decoder = %#v, want nil", d)
	}
	if err == nil || !strings.Contains(err.Error(), "tag size") {
		t.Errorf("error = %v, want an error containing %q", err, "tag size")
	}
}

func TestCreateDecoder_WhenTheLengthSizeIsTooSmall(t *testing.T) {
	d, err := CreateDecoder(2, 0, binary.BigEndian)

	if d != nil {
		t.Errorf("decoder = %#v, want nil", d)
	}
	if err == nil || !strings.Contains(err.Error(), "length size") {
		t.Errorf("error = %v, want an error containing %q", err, "length size")
	}
}

func TestCreateDecoder_WhenTheLengthSizeIsTooBig(t *testing.T) {
	d, err := CreateDecoder(2, 10, binary.BigEndian)

	if d != nil {
		t.Errorf("decoder = %#v, want nil", d)
	}
	if err == nil || !strings.Contains(err.Error(), "length size") {
		t.Errorf("error = %v, want an error containing %q", err, "length size")
	}
}

func TestDecodeSingle_WhenLengthExceedsIntRange(t *testing.T) {
	d := MustCreateDecoder(maxTagSize, maxLenSize, binary.BigEndian)
	input := make([]byte, int(maxTagSize+maxLenSize))
	binary.BigEndian.PutUint64(input[int(maxTagSize):], ^uint64(0))

	_, read, err := d.DecodeSingle(input)
	if err == nil {
		t.Fatal("DecodeSingle() returned nil error for an unrepresentable length")
	}
	if read != 0 {
		t.Errorf("bytes read = %d, want 0", read)
	}
}
