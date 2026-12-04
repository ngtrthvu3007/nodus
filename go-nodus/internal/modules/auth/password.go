package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"

	"go-nodus/internal/httpx"
)

const (
	minPasswordLength = 12
	maxPasswordLength = 64
)

// argon2id parameters (OWASP minimum). They are stored in each hash, so they can be raised later.
const (
	argonMemoryKiB  = 19 * 1024
	argonIterations = 2
	argonThreads    = 1
	argonSaltLength = 16
	argonKeyLength  = 32
)

// Common passwords of 12 to 64 characters, one per line, lowercase. Shorter ones are refused by length anyway.
//
//go:embed common_passwords.txt
var commonPasswordsFile string

var commonPasswords = parseCommonPasswords(commonPasswordsFile)

var errMalformedHash = errors.New("malformed password hash")

var errWeakPassword = httpx.NewError(
	http.StatusBadRequest,
	"invalid_params",
	"Password must be 12-64 characters and not a common password",
)

func parseCommonPasswords(file string) map[string]bool {
	passwords := map[string]bool{}
	for _, line := range strings.Split(file, "\n") {
		password := strings.TrimSpace(line)
		if password != "" {
			passwords[strings.ToLower(password)] = true
		}
	}

	return passwords
}

// checkPassword counts characters, not bytes, so accented letters count once.
// No rule on upper case, digits or symbols.
func checkPassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < minPasswordLength || length > maxPasswordLength {
		return errWeakPassword
	}

	if commonPasswords[strings.ToLower(password)] {
		return errWeakPassword
	}

	return nil
}

// hashPassword returns a PHC string: $argon2id$v=19$m=19456,t=2,p=1$<salt>$<key>.
func hashPassword(password string) string {
	salt := make([]byte, argonSaltLength)
	// Never fails since Go 1.24: it crashes the program instead of returning an error.
	_, _ = rand.Read(salt)

	key := argon2.IDKey([]byte(password), salt, argonIterations, argonMemoryKiB, argonThreads, argonKeyLength)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemoryKiB,
		argonIterations,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

// verifyPassword reads the parameters from the hash itself, so hashes made with older parameters still verify.
func verifyPassword(password string, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errMalformedHash
	}

	var version int
	_, err := fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil || version != argon2.Version {
		return false, errMalformedHash
	}

	var memoryKiB, iterations uint32
	var threads uint8
	_, err = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memoryKiB, &iterations, &threads)
	if err != nil {
		return false, errMalformedHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errMalformedHash
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, errMalformedHash
	}

	candidate := argon2.IDKey([]byte(password), salt, iterations, memoryKiB, threads, uint32(len(key)))

	return subtle.ConstantTimeCompare(key, candidate) == 1, nil
}

// normalizePassword makes the same password typed on two keyboards the same bytes: "é" can be one code point or
// "e" plus an accent (NFD, common on macOS). NFC is applied on register, login and re-authentication alike.
func normalizePassword(password string) string {
	return norm.NFC.String(password)
}

// PasswordHasher runs argon2id at most a few times at once: each run takes 19 MiB, so a burst of logins or
// registrations cannot run the server out of memory. A caller waits for a free slot, or gives up with its context.
// It also holds a hash of a random password, to verify against when an email has no account.
type PasswordHasher struct {
	slots     chan struct{}
	dummyHash string
}

func NewPasswordHasher(maxConcurrent int) *PasswordHasher {
	return &PasswordHasher{slots: make(chan struct{}, maxConcurrent), dummyHash: hashPassword(generateSecret())}
}

func (hasher *PasswordHasher) hash(ctx context.Context, password string) (string, error) {
	release, err := hasher.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()

	return hashPassword(password), nil
}

func (hasher *PasswordHasher) verify(ctx context.Context, password string, encodedHash string) (bool, error) {
	release, err := hasher.acquire(ctx)
	if err != nil {
		return false, err
	}
	defer release()

	return verifyPassword(password, encodedHash)
}

// verifyDummy spends the time of a real check, so an unknown email answers as slowly as a wrong password and the
// response time does not tell which emails have an account.
func (hasher *PasswordHasher) verifyDummy(ctx context.Context, password string) error {
	_, err := hasher.verify(ctx, password, hasher.dummyHash)
	return err
}

func (hasher *PasswordHasher) acquire(ctx context.Context) (release func(), err error) {
	select {
	case hasher.slots <- struct{}{}:
		return func() { <-hasher.slots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
