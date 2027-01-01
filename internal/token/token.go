// Package token creates random secrets and the hashes stored in their place.
package token

import (
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/oauth2"
)

// Token is a new secret along with its hash. Only the hash should be stored.
type Token struct {
	Value string
	Hash  string
}

// Hash returns the hex encoded SHA-256 of a token value.
func Hash(value string) string {
	bytes := sha256.Sum256([]byte(value))
	return hex.EncodeToString(bytes[:])
}

// New creates a random token.
func New() Token {
	value := oauth2.GenerateVerifier()

	return Token{
		Value: value,
		Hash:  Hash(value),
	}
}
