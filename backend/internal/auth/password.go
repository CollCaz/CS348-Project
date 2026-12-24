package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// RFC 9106 section 4, second recommended Argon2id profile.
const (
	memoryKiB   = 64 * 1024
	iterations  = 3
	parallelism = 4
	saltSize    = 16
	keySize     = 32
)

var passwordPrefix = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$",
	argon2.Version, memoryKiB, iterations, parallelism)

func validPassword(password string) bool {
	n := utf8.RuneCountInString(password)
	return n >= 8 && n <= 128 && utf8.ValidString(password) &&
		strings.ContainsFunc(password, func(r rune) bool { return !unicode.IsSpace(r) })
}

func HashPassword(password string) (string, error) {
	if !validPassword(password) {
		return "", errors.New("password must be 8 to 128 characters and cannot be blank")
	}

	salt := make([]byte, saltSize)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, iterations, memoryKiB, parallelism, keySize)
	enc := base64.RawStdEncoding
	return passwordPrefix + enc.EncodeToString(salt) + "$" + enc.EncodeToString(key), nil
}

// VerifyPassword accepts only the profile we write so stored values cannot set the work factor.
func VerifyPassword(password, encoded string) bool {
	body, ok := strings.CutPrefix(encoded, passwordPrefix)
	if !ok || !validPassword(password) {
		return false
	}

	enc := base64.RawStdEncoding.Strict()
	saltText, keyText, ok := strings.Cut(body, "$")
	if !ok || len(saltText) != enc.EncodedLen(saltSize) || len(keyText) != enc.EncodedLen(keySize) {
		return false
	}
	salt, err := enc.DecodeString(saltText)
	if err != nil || len(salt) != saltSize {
		return false
	}
	key, err := enc.DecodeString(keyText)
	if err != nil || len(key) != keySize {
		return false
	}

	actual := argon2.IDKey([]byte(password), salt, iterations, memoryKiB, parallelism, keySize)
	return subtle.ConstantTimeCompare(actual, key) == 1
}
