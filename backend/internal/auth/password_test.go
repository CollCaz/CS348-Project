package auth

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/argon2"
)

func TestHashPassword(t *testing.T) {
	const password = " demo password "
	first, err := HashPassword(password)
	require.NoError(t, err)
	second, err := HashPassword(password)
	require.NoError(t, err)

	var previousSalt string
	for _, encoded := range []string{first, second} {
		parts := strings.Split(encoded, "$")
		require.Len(t, parts, 6)
		require.Equal(t, []string{"", "argon2id", "v=19", "m=65536,t=3,p=4"}, parts[:4])
		require.NotEqual(t, previousSalt, parts[4])
		previousSalt = parts[4]

		salt, err := base64.RawStdEncoding.DecodeString(parts[4])
		require.NoError(t, err)
		require.Len(t, salt, 16)
		key := argon2.IDKey([]byte(password), salt, 3, 65536, 4, 32)
		require.Equal(t, base64.RawStdEncoding.EncodeToString(key), parts[5])
		require.True(t, VerifyPassword(password, encoded))
	}
	require.False(t, VerifyPassword("demo password", first))
	require.False(t, VerifyPassword("wrong password", first))
}

func TestPasswordLength(t *testing.T) {
	for _, password := range []string{" 123456 ", strings.Repeat("س", 128)} {
		encoded, err := HashPassword(password)
		require.NoError(t, err)
		require.True(t, VerifyPassword(password, encoded))
	}

	for _, password := range []string{
		"", strings.Repeat("س", 7), strings.Repeat("x", 129), "        ", "invalid\xff",
	} {
		encoded, err := HashPassword(password)
		require.Error(t, err)
		require.Empty(t, encoded)
	}
}

func TestVerifyPasswordRejectsMalformedHashes(t *testing.T) {
	const password = "demo password"
	encoded, err := HashPassword(password)
	require.NoError(t, err)
	parts := strings.Split(encoded, "$")
	salt, key := parts[4], parts[5]

	for name, malformed := range map[string]string{
		"empty":             "",
		"plaintext":         password,
		"wrong algorithm":   strings.Replace(encoded, "argon2id", "argon2i", 1),
		"wrong version":     strings.Replace(encoded, "v=19", "v=16", 1),
		"excessive memory":  strings.Replace(encoded, "m=65536", "m=99999999999", 1),
		"zero iterations":   strings.Replace(encoded, "t=3", "t=0", 1),
		"zero parallelism":  strings.Replace(encoded, "p=4", "p=0", 1),
		"missing separator": passwordPrefix + salt + key,
		"short salt":        passwordPrefix + salt[1:] + "$" + key,
		"invalid salt":      passwordPrefix + "!" + salt[1:] + "$" + key,
		"invalid key":       passwordPrefix + salt + "$!" + key[1:],
		"short key":         encoded[:len(encoded)-1],
		"extra field":       encoded + "$extra",
		"newline":           encoded + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			require.False(t, VerifyPassword(password, malformed))
		})
	}
}
