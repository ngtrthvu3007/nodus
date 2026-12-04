package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestCheckPassword(t *testing.T) {
	cases := []struct {
		password string
		valid    bool
	}{
		{"short pass", false},
		{"long enough passphrase", true},
		{"mật khẩu dài", true},
		{strings.Repeat("a", 64) + "b", false},
		{"Password1234", false},
		{"correct horse battery", true},
	}

	for _, testCase := range cases {
		err := checkPassword(testCase.password)
		if testCase.valid && err != nil {
			t.Fatalf("%q must be accepted, got %v", testCase.password, err)
		}

		if !testCase.valid && !errors.Is(err, errWeakPassword) {
			t.Fatalf("%q must be refused", testCase.password)
		}
	}
}

func TestHashPassword(t *testing.T) {
	hash := hashPassword("correct horse battery")

	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash = %q", hash)
	}

	if hash == hashPassword("correct horse battery") {
		t.Fatal("each hash must use its own salt")
	}

	ok, err := verifyPassword("correct horse battery", hash)
	if err != nil || !ok {
		t.Fatalf("right password: ok=%v err=%v", ok, err)
	}

	ok, err = verifyPassword("wrong horse battery", hash)
	if err != nil || ok {
		t.Fatalf("wrong password: ok=%v err=%v", ok, err)
	}

	_, err = verifyPassword("anything", "$bcrypt$x")
	if !errors.Is(err, errMalformedHash) {
		t.Fatal("a malformed hash must be reported")
	}
}

func TestGenerateToken(t *testing.T) {
	token := generateToken()

	if !isToken(token) || len(token) != len(tokenPrefix)+43 {
		t.Fatalf("token = %q", token)
	}

	if hashSecret(token) == hashSecret(generateToken()) {
		t.Fatal("tokens must differ")
	}

	if len(hashSecret(token)) != 64 {
		t.Fatal("SHA-256 hex must be 64 characters")
	}
}

// With one slot, a second hash waits until the first is done; a caller that gives up gets its context's error.
func TestPasswordHasherLimitsConcurrency(t *testing.T) {
	hasher := NewPasswordHasher(1)

	release, err := hasher.acquire(context.Background())
	if err != nil {
		t.Fatalf("first slot: %v", err)
	}

	waiting, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err = hasher.hash(waiting, "correct horse battery staple")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("hash while the only slot is taken = %v, want to wait and give up", err)
	}

	release()

	_, err = hasher.hash(context.Background(), "correct horse battery staple")
	if err != nil {
		t.Fatalf("hash once the slot is free: %v", err)
	}
}

func TestVerifyDummy(t *testing.T) {
	hasher := NewPasswordHasher(1)

	err := hasher.verifyDummy(context.Background(), "any password at all")
	if err != nil {
		t.Fatalf("verifyDummy must run a real argon2 check without error: %v", err)
	}
}

// "é" typed as one code point or as "e" plus an accent is the same password.
func TestNormalizePassword(t *testing.T) {
	composed := "café au lait daily"
	decomposed := "café au lait daily"

	if normalizePassword(composed) != normalizePassword(decomposed) {
		t.Fatal("NFC must make both spellings equal")
	}
}

func TestTruncateRunes(t *testing.T) {
	long := strings.Repeat("ố", 300)

	cut := truncateRunes(long, maxUserAgentLength)
	if utf8.RuneCountInString(cut) != maxUserAgentLength || !utf8.ValidString(cut) {
		t.Fatalf("cut to %d characters, valid=%v", utf8.RuneCountInString(cut), utf8.ValidString(cut))
	}

	if truncateRunes("Mozilla/5.0", maxUserAgentLength) != "Mozilla/5.0" {
		t.Fatal("a short value must stay as is")
	}
}
