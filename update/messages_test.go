package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/go-cli-kit/i18n"
)

func TestTablesParity(t *testing.T) {
	if diff := i18n.Parity(tables); diff != nil {
		t.Fatal(diff)
	}
}

func TestMessage(t *testing.T) {
	for _, tt := range []struct {
		err      error
		en, es   string
		wrapping bool
	}{
		{ErrUnsigned, "the release is not signed", "la versión publicada no está firmada", true},
		{ErrNoPublicKey, "this build has no release signing key", "este programa no trae la clave para verificar versiones", true},
		{ErrSignatureMismatch, "the signature of the release does not match", "la firma de la versión no coincide", true},
		{ErrChecksumMismatch, "the downloaded file does not match its checksum", "el archivo descargado no coincide con su checksum", true},
		{ErrNoAsset, "the release does not have the file needed", "la versión no tiene el archivo necesario", true},
	} {
		wrapped := fmt.Errorf("context: %w", tt.err)
		if got := Message(wrapped, i18n.En); got != tt.en {
			t.Errorf("en %v = %q", tt.err, got)
		}
		if got := Message(wrapped, i18n.Es); got != tt.es {
			t.Errorf("es %v = %q", tt.err, got)
		}
	}
	other := errors.New("something else")
	if got := Message(other, i18n.Es); got != "something else" {
		t.Errorf("unknown error = %q", got)
	}
}

// The texts of 0.1.0 stay the same for those who print err.Error(), and the errors can now be recognised.
func TestErrorsKeepText(t *testing.T) {
	pub, priv := newKey(t)
	if err := Verify("1.0.0", []byte("x"), Sign("1.0.0", []byte("y"), priv), pub); !errors.Is(err, ErrSignatureMismatch) || !strings.Contains(err.Error(), "signature") {
		t.Errorf("Verify = %v", err)
	}
	files, key := signed(t, "0.3.0", checksumsName, "%x  "+tool+"\n")
	files[tool] = []byte("malware")
	c := server(t, "v0.3.0", files)
	c.PublicKey = key
	if _, err := fetch(t, c, filepath.Join(t.TempDir(), "new")); !errors.Is(err, ErrChecksumMismatch) || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("altered file = %v", err)
	}
	files, key = signed(t, "0.3.0", checksumsName, "%x  "+tool+"\n")
	c = server(t, "v0.3.0", files)
	c.PublicKey = key
	r, err := c.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "new")
	if err := c.Fetch(context.Background(), r, "tool_plan9", dest); !errors.Is(err, ErrNoAsset) || !strings.Contains(err.Error(), "has no checksum") {
		t.Errorf("no checksum = %v", err)
	}
	// the checksums list the file but the release does not carry it
	delete(files, tool)
	c = server(t, "v0.3.0", files)
	c.PublicKey = key
	if r, err = c.Latest(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := c.Fetch(context.Background(), r, tool, dest); !errors.Is(err, ErrNoAsset) || !strings.Contains(err.Error(), "has no file") {
		t.Errorf("no file = %v", err)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Error("a file was written")
	}
}

func TestMessageNil(t *testing.T) {
	if got := Message(nil, i18n.Es); got != "" {
		t.Errorf("Message(nil) = %q", got)
	}
}

func TestMessageKeepsDetail(t *testing.T) {
	err := &kindError{ErrNoAsset, "the release 1 has no file x", "x"}
	if got := Message(err, i18n.Es); got != "la versión no tiene el archivo necesario: x" {
		t.Errorf("es = %q", got)
	}
	// an unsigned release still reads as in 0.1.0 and now says which version, in either language
	files, key := signed(t, "0.3.0", checksumsName, "%x  "+tool+"\n")
	delete(files, signatureName)
	c := server(t, "v0.3.0", files)
	c.PublicKey = key
	_, ferr := fetch(t, c, filepath.Join(t.TempDir(), "new"))
	if ferr == nil || ferr.Error() != "the release is not signed: 0.3.0" || !errors.Is(ferr, ErrUnsigned) {
		t.Fatalf("Fetch = %v", ferr)
	}
	if got := Message(ferr, i18n.Es); got != "la versión publicada no está firmada: 0.3.0" {
		t.Errorf("es = %q", got)
	}
}

func TestSentinelsReadAsSentences(t *testing.T) {
	if ErrChecksumMismatch.Error() != "the file does not match its checksum" || ErrNoAsset.Error() != "a file is missing in the release" {
		t.Errorf("%q, %q", ErrChecksumMismatch, ErrNoAsset)
	}
}
