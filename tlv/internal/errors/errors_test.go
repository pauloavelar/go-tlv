package errors

import (
	"testing"
)

func TestNewInvalidSizeError(t *testing.T) {
	err := NewInvalidSizeError("field", 1, 2, 3)

	if err == nil {
		t.Fatal("NewInvalidSizeError() returned nil")
	}
	if got, want := err.Error(), "invalid field size: 1 (must be between 2 and 3)"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

func TestNewLengthMismatchError(t *testing.T) {
	expected := "value length mismatch, expected 5 bytes but only 4 bytes are available, data may be corrupted"

	err := NewLengthMismatchError(5, []byte("12345678"), 4)

	if err == nil {
		t.Fatal("NewLengthMismatchError() returned nil")
	}
	if got := err.Error(); got != expected {
		t.Errorf("error = %q, want %q", got, expected)
	}
}

func TestNewMessageTooShortError(t *testing.T) {
	err := NewMessageTooShortError([]byte("123"))

	if err == nil {
		t.Fatal("NewMessageTooShortError() returned nil")
	}
	if got, want := err.Error(), "message is too short (3 bytes), data may be corrupted"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}
