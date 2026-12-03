package auth

import "testing"

// TestParseTrustedInvalid — проверяет сценарий parse trusted invalid.
func TestParseTrustedInvalid(t *testing.T) {
	if _, err := ParseTrusted([]string{"nope"}); err == nil {
		t.Fatal("expected error")
	}
}
