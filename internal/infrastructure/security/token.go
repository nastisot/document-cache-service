package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

const tokenLength = 32

type OpaqueTokenProvider struct{}

func NewTokenProvider() *OpaqueTokenProvider {
	return &OpaqueTokenProvider{}
}

func (p *OpaqueTokenProvider) Generate() (string, error) {
	data := make([]byte, tokenLength)

	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func (p *OpaqueTokenProvider) Hash(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}
