package tlv

import (
	"bytes"
	"errors"
	"testing"
)

type failingReader struct{}

func (*failingReader) Read(_ []byte) (n int, err error) {
	return 0, errors.New("forcing reader error")
}

func TestDecodeReader(t *testing.T) {
	reader := bytes.NewReader(data)

	nodes, err := DecodeReader(reader)

	if err != nil {
		t.Fatalf("DecodeReader() error = %v, want nil", err)
	}
	if got := len(nodes); got != 1 {
		t.Fatalf("len(nodes) = %d, want 1", got)
	}
	if got := nodes[0].Tag; got != Tag(0x0001) {
		t.Errorf("got %v, want %v", got, Tag(0x0001))
	}
	if got := nodes[0].Length; got != Length(71) {
		t.Errorf("got %v, want %v", got, Length(71))
	}
	if got := len(nodes[0].Value); got != 71 {
		t.Errorf("got %v, want %v", got, 71)
	}
}

func TestDecodeReader_WhenTheReaderFails(t *testing.T) {
	reader := new(failingReader)

	nodes, err := DecodeReader(reader)

	if err == nil {
		t.Error("expected non-nil value")
	}
	if nodes != nil {
		t.Errorf("unexpected non-nil value: %v", nodes)
	}
}

func TestDecodeSingle_WhenTheDataIsCorrupted(t *testing.T) {
	corrupted := data[:len(data)-5]

	node, read, err := DecodeSingle(corrupted)

	if err == nil {
		t.Error("expected non-nil value")
	}
	if read != 0 {
		t.Errorf("bytes read = %d, want 0", read)
	}
	if node.Tag != 0 || node.Length != 0 || len(node.Value) != 0 || len(node.Raw) != 0 || node.decoder != nil {
		t.Errorf("node = %#v, want zero value", node)
	}
}

func TestDecodeBytes_WhenTheDataIsCorrupted(t *testing.T) {
	corrupted := make([]byte, 0, len(data)*2-5)
	corrupted = append(corrupted, data...)
	corrupted = append(corrupted, data[:len(data)-5]...)

	node, err := DecodeBytes(corrupted)

	if err == nil {
		t.Error("expected non-nil value")
	}
	if node != nil {
		t.Errorf("unexpected non-nil value: %v", node)
	}
}
