package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/letkode/go-cli-kit/update"
)

func env(value string) func(string) string {
	return func(name string) string {
		if name == "RELEASE_SIGNING_KEY" {
			return value
		}
		return ""
	}
}

func genkeyIn(t *testing.T, dir string) (pubFile, seed string) {
	t.Helper()
	pubFile = filepath.Join(dir, "release.pub")
	var out bytes.Buffer
	if err := run([]string{"genkey", "-pub", pubFile}, &out, false, env("")); err != nil {
		t.Fatal(err)
	}
	return pubFile, out.String()
}

func TestGenkeyAndSign(t *testing.T) {
	dir := t.TempDir()
	pubFile, seed := genkeyIn(t, dir)
	in, out := filepath.Join(dir, "sums"), filepath.Join(dir, "sums.sig")
	sums := []byte("abc  tool\n")
	if err := os.WriteFile(in, sums, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"sign", "-pub", pubFile, "1.0.0", in, out}, io.Discard, false, env(seed)); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(pubFile)
	pub, err := update.ParsePublicKey(string(text))
	if err != nil {
		t.Fatal(err)
	}
	sig, _ := os.ReadFile(out)
	if err := update.Verify("1.0.0", sums, sig, pub); err != nil {
		t.Fatal(err)
	}
}

func TestGenkeyRefuses(t *testing.T) {
	pubFile := filepath.Join(t.TempDir(), "release.pub")
	if err := run([]string{"genkey", "-pub", pubFile}, io.Discard, true, env("")); err == nil {
		t.Error("showed the private key on a terminal")
	}
	if _, err := os.Stat(pubFile); err == nil {
		t.Error("wrote a public key")
	}
	if err := os.WriteFile(pubFile, []byte("kept\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"genkey", "-pub", pubFile}, io.Discard, false, env("")); err == nil {
		t.Error("replaced a key")
	}
	if got, _ := os.ReadFile(pubFile); string(got) != "kept\n" {
		t.Errorf("pub = %q", got)
	}
}

func TestSignRefuses(t *testing.T) {
	dir := t.TempDir()
	pubFile, _ := genkeyIn(t, dir)
	_, otherSeed := genkeyIn(t, t.TempDir())
	in, out := filepath.Join(dir, "sums"), filepath.Join(dir, "sums.sig")
	if err := os.WriteFile(in, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, seed := range map[string]string{"no key": "", "another key": otherSeed} {
		if err := run([]string{"sign", "-pub", pubFile, "1.0.0", in, out}, io.Discard, false, env(seed)); err == nil {
			t.Errorf("%s: signed", name)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%s: wrote a signature", name)
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

// A public key whose private half was lost must not stay behind.
func TestGenkeyUndoesOnLostPrivateKey(t *testing.T) {
	pubFile := filepath.Join(t.TempDir(), "release.pub")
	if err := run([]string{"genkey", "-pub", pubFile}, brokenWriter{}, false, env("")); err == nil {
		t.Fatal("want an error")
	}
	if _, err := os.Stat(pubFile); err == nil {
		t.Fatal("the public key was left")
	}
}
