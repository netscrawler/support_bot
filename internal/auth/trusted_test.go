package auth

import "testing"

func TestParseTrustedInvalid(t *testing.T) {
	if _, err := ParseTrusted([]string{"nope"}); err == nil {
		t.Fatal("expected error")
	}
}
