package utils

import (
	"testing"
)

func TestMaxInt(t *testing.T) {
	if got := MaxInt(1, 9); got != 9 {
		t.Errorf("MaxInt(1, 9) = %d, want 9", got)
	}
	if got := MaxInt(8, 2); got != 8 {
		t.Errorf("MaxInt(8, 2) = %d, want 8", got)
	}
}
