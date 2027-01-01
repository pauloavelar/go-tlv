package tlv

import (
	"testing"
)

func TestNodes_HasTag_WhenTheTagIsPresent(t *testing.T) {
	tag := Tag(0x1234)
	nodes := Nodes{
		Node{Tag: tag, Value: []byte{}},
		Node{Tag: 0x4321, Value: []byte{}},
	}

	if !nodes.HasTag(tag) {
		t.Errorf("HasTag(%#x) = false, want true", tag)
	}
}

func TestNodes_HasTag_WhenTheTagIsNotPresent(t *testing.T) {
	nodes := Nodes{
		Node{Tag: 0x1, Value: []byte{}},
		Node{Tag: 0x2, Value: []byte{}},
	}

	if nodes.HasTag(0x3) {
		t.Error("HasTag(0x3) = true, want false")
	}
}
