package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// ErrNoPublicKey means there is no usable key to verify releases with.
var ErrNoPublicKey = errors.New("no release signing key")

// ErrSignatureMismatch means the signature does not match the checksums, the version or the key.
var ErrSignatureMismatch = errors.New("the signature of the release does not match")

// ParsePublicKey reads a base64 public key, usually a file embedded by the tool.
func ParsePublicKey(text string) (ed25519.PublicKey, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, ErrNoPublicKey
	}
	key, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: invalid public key", ErrNoPublicKey)
	}
	return key, nil
}

// message is what gets signed: the checksums bound to their version, so an
// old signed release cannot be passed off as a new one.
func message(version string, checksums []byte) []byte {
	return append([]byte("release "+strings.TrimPrefix(version, "v")+"\n"), checksums...)
}

// Sign returns the base64 signature of the checksums of a version.
func Sign(version string, checksums []byte, key ed25519.PrivateKey) []byte {
	sig := ed25519.Sign(key, message(version, checksums))
	return []byte(base64.StdEncoding.EncodeToString(sig) + "\n")
}

// Verify checks a signature made by Sign.
func Verify(version string, checksums, signature []byte, key ed25519.PublicKey) error {
	if len(key) != ed25519.PublicKeySize {
		return ErrNoPublicKey // ed25519.Verify panics on it
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil || !ed25519.Verify(key, message(version, checksums), sig) {
		return ErrSignatureMismatch
	}
	return nil
}
