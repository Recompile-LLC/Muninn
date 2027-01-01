package utils

import (
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/oauth2"
)

type SecureToken struct {
	Token string
	Hash  string
}

func HashToken(token string) string {
	bytes := sha256.Sum256([]byte(token))
	return hex.EncodeToString(bytes[:])
}

func NewSecureToken() SecureToken {
	token := oauth2.GenerateVerifier()
	hash := HashToken(token)

	return SecureToken{
		Token: token,
		Hash:  hash,
	}
}
