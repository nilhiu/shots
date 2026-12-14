package id

import "testing"

func TestBase62(t *testing.T) {
	code, err := Base62()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(code) != codeLength {
		t.Fatalf("expected code length %d, got %d", codeLength, len(code))
	}
}
