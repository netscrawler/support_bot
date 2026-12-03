package auth

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

// TestHashAndCheck — проверяет сценарий hash and check.
func TestHashAndCheck(t *testing.T) {
	pw := "correct horse battery"

	h, err := HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=1$") ||
		strings.Contains(h, pw) {
		t.Fatalf("bad hash %q", h)
	}

	if !CheckPassword(h, pw) || CheckPassword(h, pw+"x") {
		t.Fatal("check mismatch")
	}

	h2, _ := HashPassword(pw)
	if h == h2 {
		t.Fatal("salt must differ")
	}
}

// TestCheckForeignParams — проверяет сценарий check foreign params.
func TestCheckForeignParams(t *testing.T) {
	enc := base64.RawStdEncoding
	salt := []byte("0123456789abcdef")
	key := argon2.IDKey([]byte("secret"), salt, 1, 1024, 2, 24)
	h := "$argon2id$v=19$m=1024,t=1,p=2$" + enc.EncodeToString(
		salt,
	) + "$" + enc.EncodeToString(
		key,
	)

	if !CheckPassword(h, "secret") || CheckPassword(h, "other") {
		t.Fatal("foreign params not honored")
	}

	huge := "$argon2id$v=19$m=1073741824,t=1,p=1$" + enc.EncodeToString(
		salt,
	) + "$" + enc.EncodeToString(
		key,
	)
	if CheckPassword(huge, "secret") {
		t.Fatal("huge memory must be rejected")
	}
}

// TestCheckBroken — проверяет сценарий check broken.
func TestCheckBroken(t *testing.T) {
	for _, h := range []string{
		"", "garbage", "$argon2id$", "$argon2i$v=19$m=1024,t=1,p=1$AAAA$AAAA",
		"$argon2id$v=18$m=1024,t=1,p=1$AAAA$AAAA", "$argon2id$v=19$m=x,t=1,p=1$AAAA$AAAA",
		"$argon2id$v=19$m=1024,t=1,p=1$!!$AAAA", "$argon2id$v=19$m=1024,t=1,p=1$AAAA$",
		"$argon2id$v=19$m=1024,t=1,p=1$AAAA$AAAA$extra",
	} {
		if CheckPassword(h, "x") {
			t.Errorf("%q accepted", h)
		}
	}
}

// TestCheckDummy — проверяет сценарий check dummy.
func TestCheckDummy(*testing.T) { CheckDummy("whatever") }

// TestValidatePassword — проверяет сценарий validate password.
func TestValidatePassword(t *testing.T) {
	cases := []struct {
		name string
		pw   string
		want error
	}{
		{"11 chars", strings.Repeat("a", 11), ErrPasswordTooShort},
		{"12 chars", strings.Repeat("a", 12), nil},
		{"128 cyrillic", strings.Repeat("я", 128), nil},
		{"129 chars", strings.Repeat("a", 129), ErrPasswordTooLong},
		{"128 emoji 512 bytes", strings.Repeat("😀", 128), nil},
		{"129 emoji", strings.Repeat("😀", 129), ErrPasswordTooLong},
		{"spaces kept", "  abcdefgh  ", nil},
		{"invalid utf8", "abcdefghijkl\xff", ErrPasswordInvalid},
	}
	for _, c := range cases {
		if got := ValidatePassword(c.pw); !errors.Is(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
