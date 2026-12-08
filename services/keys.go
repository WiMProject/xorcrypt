package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

// keyAlphabet omits characters that are easy to confuse when read aloud.
const keyAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NewAPIKey returns the plaintext token, its display prefix, and its SHA-256
// hash. Only the hash and prefix are stored.
func NewAPIKey() (plain, prefix, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}

	plain = "xk_" + base64.RawURLEncoding.EncodeToString(buf)
	prefix = plain[:11]
	hash = HashToken(plain)

	return plain, prefix, hash, nil
}

// HashToken returns the hex SHA-256 of a bearer token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NewLicenseKey builds a human-readable key in XXXX-XXXX-XXXX-XXXX form.
func NewLicenseKey() (string, error) {
	const groups, size = 4, 4

	buf := make([]byte, groups*size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	var b strings.Builder
	b.Grow(groups*size + groups - 1)
	for i, v := range buf {
		if i > 0 && i%size == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(keyAlphabet[int(v)%len(keyAlphabet)])
	}

	return b.String(), nil
}

// NormalizeLicenseKey upper-cases and strips whitespace so lookups are stable.
func NormalizeLicenseKey(key string) string {
	key = strings.ToUpper(strings.TrimSpace(key))
	return strings.ReplaceAll(key, " ", "")
}
