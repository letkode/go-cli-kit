package update

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func newKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

// The message is what installed programs verify: it must never change.
func TestSignedMessage(t *testing.T) {
	pub, priv := newKey(t)
	out := string(Sign("v0.4.0", []byte("abc  tool\n"), priv))
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("signature %q does not end in a newline", out)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out))
	if err != nil || !ed25519.Verify(pub, []byte("release 0.4.0\nabc  tool\n"), sig) {
		t.Fatalf("unexpected signed message (%v)", err)
	}
}

func TestVerify(t *testing.T) {
	pub, priv := newKey(t)
	other, _ := newKey(t)
	sums := []byte("abc  tool\n")
	sig := Sign("0.4.0", sums, priv)
	for _, v := range []string{"0.4.0", "v0.4.0"} {
		if err := Verify(v, sums, sig, pub); err != nil {
			t.Errorf("Verify(%s) = %v", v, err)
		}
	}
	bad := map[string]error{
		"other version":   Verify("0.3.0", sums, sig, pub),
		"other checksums": Verify("0.4.0", []byte("x"), sig, pub),
		"other key":       Verify("0.4.0", sums, sig, other),
		"not base64":      Verify("0.4.0", sums, []byte("!!"), pub),
	}
	for name, err := range bad {
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := Verify("0.4.0", sums, sig, nil); !errors.Is(err, ErrNoPublicKey) {
		t.Errorf("no key: %v", err)
	}
}

func TestParsePublicKey(t *testing.T) {
	pub, _ := newKey(t)
	got, err := ParsePublicKey(base64.StdEncoding.EncodeToString(pub) + "\n")
	if err != nil || !got.Equal(pub) {
		t.Fatalf("ParsePublicKey = %v, %v", got, err)
	}
	if _, err := ParsePublicKey(""); !errors.Is(err, ErrNoPublicKey) {
		t.Errorf("empty: %v", err)
	}
	if _, err := ParsePublicKey("abc"); err == nil {
		t.Error("invalid key accepted")
	}
}

func TestMalformedPublicKeyIsNoPublicKey(t *testing.T) {
	for _, text := range []string{"AAAA", "not base64!"} {
		if _, err := ParsePublicKey(text); !errors.Is(err, ErrNoPublicKey) {
			t.Errorf("ParsePublicKey(%q) = %v", text, err)
		}
	}
}
