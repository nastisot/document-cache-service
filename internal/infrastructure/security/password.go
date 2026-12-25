package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory      uint32 = 64 * 1024
	argonIterations  uint32 = 3
	argonParallelism uint8  = 2
	argonSaltLength         = 16
	argonKeyLength   uint32 = 32
)

type Argon2Hasher struct {
	slots chan struct{}
}

func NewArgon2Hasher() *Argon2Hasher {
	return &Argon2Hasher{
		slots: make(chan struct{}, 2),
	}
}

func (h *Argon2Hasher) Hash(password string) (string, error) {
	salt := make([]byte, argonSaltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	hash := h.deriveKey(password, salt)
	encoding := base64.RawStdEncoding

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonIterations,
		argonParallelism,
		encoding.EncodeToString(salt),
		encoding.EncodeToString(hash),
	), nil
}

func (h *Argon2Hasher) deriveKey(password string, salt []byte) []byte {
	h.slots <- struct{}{}
	defer func() {
		<-h.slots
	}()

	return argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, argonKeyLength)
}

func (h *Argon2Hasher) Verify(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, fmt.Errorf("invalid password hash format")
	}

	expectedVersion := fmt.Sprintf("v=%d", argon2.Version)

	if parts[2] != expectedVersion {
		return false, fmt.Errorf("unsupported argon2 version")
	}

	expectedParams := fmt.Sprintf("m=%d,t=%d,p=%d", argonMemory, argonIterations, argonParallelism)

	if parts[3] != expectedParams {
		return false, fmt.Errorf("unsupported argon2 parameters")
	}

	encoding := base64.RawStdEncoding

	salt, err := encoding.DecodeString(parts[4])
	if err != nil || len(salt) != argonSaltLength {
		return false, fmt.Errorf("invalid password salt")
	}

	expectedHash, err := encoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) != int(argonKeyLength) {
		return false, fmt.Errorf("invalid password hash")
	}

	actualHash := h.deriveKey(password, salt)

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
