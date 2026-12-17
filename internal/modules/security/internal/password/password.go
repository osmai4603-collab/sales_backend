package password

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const (
	algorithmPrefix = "pbkdf2_sha256"
	defaultIter     = 100000
	saltBytes       = 16
	keyBytes        = 32
)

// Hash hashes a plaintext password using PBKDF2-HMAC-SHA256 with a random salt.
func Hash(plaintext string) (string, error) {
	if strings.TrimSpace(plaintext) == "" {
		return "", fmt.Errorf("password must not be empty")
	}
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	derived, err := pbkdf2.Key(sha256.New, plaintext, salt, defaultIter, keyBytes)
	if err != nil {
		return "", fmt.Errorf("derive key: %w", err)
	}
	return fmt.Sprintf("%s$%d$%s$%s",
		algorithmPrefix,
		defaultIter,
		hex.EncodeToString(salt),
		hex.EncodeToString(derived),
	), nil
}

// Verify checks whether plaintext matches an encoded PBKDF2-HMAC-SHA256 hash.
func Verify(plaintext, encoded string) bool {
	if plaintext == "" || encoded == "" {
		return false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != algorithmPrefix {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil || len(salt) == 0 {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil || len(expected) == 0 {
		return false
	}
	actual, err := pbkdf2.Key(sha256.New, plaintext, salt, iter, len(expected))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
