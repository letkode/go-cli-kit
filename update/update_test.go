package update

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	tests := []struct {
		candidate, current string
		want               bool
	}{
		{"0.3.0", "0.2.0", true},
		{"v0.10.0", "0.9.9", true},
		{"1.0.0", "1.0.0", false},
		{"0.2.0", "0.3.0", false},
		{"0.3.0", "0.3.0-dev", true},
		{"0.3.0-dev", "0.3.0", false},
		{"0.3.0", "dev", false},
		{"nonsense", "0.1.0", false},
	}
	for _, tt := range tests {
		if got := Newer(tt.candidate, tt.current); got != tt.want {
			t.Errorf("Newer(%q, %q) = %v", tt.candidate, tt.current, got)
		}
	}
}

// server serves one release with the files given.
func server(t *testing.T, tag string, files map[string][]byte) Client {
	t.Helper()
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name, ok := strings.CutPrefix(r.URL.Path, "/files/"); ok {
			_, _ = w.Write(files[name])
			return
		}
		assets := []map[string]string{}
		for name := range files {
			assets = append(assets, map[string]string{"name": name, "url": s.URL + "/files/" + name})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": assets})
	}))
	t.Cleanup(s.Close)
	return Client{Repo: "o/r", API: s.URL}
}

func TestFetch(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	binary := []byte("the program")
	sums := fmt.Appendf(nil, "%x  tool_linux_amd64\n", sha256.Sum256(binary))
	good := func() map[string][]byte {
		return map[string][]byte{"tool_linux_amd64": binary, checksumsName: sums, signatureName: Sign("0.3.0", sums, priv)}
	}
	tests := []struct {
		name    string
		change  func(map[string][]byte)
		asset   string
		wantErr string
	}{
		{"signed and intact", func(map[string][]byte) {}, "tool_linux_amd64", ""},
		{"unsigned", func(f map[string][]byte) { delete(f, signatureName) }, "tool_linux_amd64", "not signed"},
		{"signed by someone else", func(f map[string][]byte) { f[signatureName] = Sign("0.3.0", sums, other) }, "tool_linux_amd64", "signature"},
		{"signature of another version", func(f map[string][]byte) { f[signatureName] = Sign("0.2.0", sums, priv) }, "tool_linux_amd64", "signature"},
		{"checksums altered", func(f map[string][]byte) { f[checksumsName] = append(sums, '\n') }, "tool_linux_amd64", "signature"},
		{"binary altered", func(f map[string][]byte) { f["tool_linux_amd64"] = []byte("malware") }, "tool_linux_amd64", "checksum"},
		{"missing platform", func(map[string][]byte) {}, "tool_plan9", "checksum"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := good()
			tt.change(files)
			c := server(t, "v0.3.0", files)
			c.PublicKey = pub
			r, err := c.Latest(context.Background())
			if err != nil || r.Version != "0.3.0" {
				t.Fatalf("Latest = %+v, %v", r, err)
			}
			dest := filepath.Join(t.TempDir(), "new")
			err = c.Fetch(context.Background(), r, tt.asset, dest)
			if tt.wantErr == "" {
				if got, rerr := os.ReadFile(dest); err != nil || rerr != nil || string(got) != string(binary) {
					t.Fatalf("Fetch = %v, file %q %v", err, got, rerr)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Fetch = %v, want %q", err, tt.wantErr)
			}
			if _, serr := os.Stat(dest); serr == nil {
				t.Fatal("a rejected file was written")
			}
			if tt.name == "unsigned" && !errors.Is(err, ErrUnsigned) {
				t.Fatalf("want ErrUnsigned, got %v", err)
			}
		})
	}
}

func TestReplace(t *testing.T) {
	dir := t.TempDir()
	dest, staged := filepath.Join(dir, "tool"), filepath.Join(dir, "tool.new")
	for path, content := range map[string]string{dest: "old", staged: "new"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Replace(dest, staged); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "new" {
		t.Fatalf("dest = %q", got)
	}
	if err := Replace(dest, filepath.Join(dir, "none")); err == nil {
		t.Fatal("want an error")
	}
	if got, _ := os.ReadFile(dest); string(got) != "new" {
		t.Fatalf("a failed replace lost the program: %q", got)
	}
}

const tool = "tool_linux_amd64"

// signed is a release of one program, signed with a new key.
func signed(t *testing.T, version, sumsName, line string) (map[string][]byte, ed25519.PublicKey) {
	t.Helper()
	pub, priv := newKey(t)
	binary := []byte("the program")
	sums := fmt.Appendf(nil, line, sha256.Sum256(binary))
	return map[string][]byte{tool: binary, sumsName: sums, sumsName + ".sig": Sign(version, sums, priv)}, pub
}

func fetch(t *testing.T, c Client, dest string) (Release, error) {
	t.Helper()
	r, err := c.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return r, c.Fetch(context.Background(), r, tool, dest)
}

func TestFetchCustomChecksumsFile(t *testing.T) {
	files, pub := signed(t, "0.5.0", "SHA256SUMS", "%x  "+tool+"\n")
	c := server(t, "0.5.0", files)
	c.PublicKey, c.ChecksumsFile = pub, "SHA256SUMS"
	dest := filepath.Join(t.TempDir(), "new")
	r, err := fetch(t, c, dest)
	if got, _ := os.ReadFile(dest); err != nil || r.Version != "0.5.0" || string(got) != "the program" {
		t.Fatalf("Fetch = %q %v, file %q", r.Version, err, got)
	}
}

func TestFetchBinaryModeChecksums(t *testing.T) {
	files, pub := signed(t, "0.3.0", checksumsName, "%x *"+tool+"\n")
	c := server(t, "v0.3.0", files)
	c.PublicKey = pub
	if _, err := fetch(t, c, filepath.Join(t.TempDir(), "new")); err != nil {
		t.Fatal(err)
	}
}

func TestFetchNoPublicKey(t *testing.T) {
	files, _ := signed(t, "0.3.0", checksumsName, "%x  "+tool+"\n")
	_, err := fetch(t, server(t, "v0.3.0", files), filepath.Join(t.TempDir(), "new"))
	if !errors.Is(err, ErrNoPublicKey) {
		t.Fatalf("Fetch = %v, want ErrNoPublicKey", err)
	}
}

func TestFetchRejectedKeepsDest(t *testing.T) {
	files, pub := signed(t, "0.3.0", checksumsName, "%x  "+tool+"\n")
	files[tool] = []byte("malware")
	c := server(t, "v0.3.0", files)
	c.PublicKey = pub
	dest := filepath.Join(t.TempDir(), "tool")
	if err := os.WriteFile(dest, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := fetch(t, c, dest); err == nil {
		t.Fatal("an altered file was accepted")
	}
	if got, _ := os.ReadFile(dest); string(got) != "old" {
		t.Fatalf("dest = %q", got)
	}
}

func TestVersionTagPrefix(t *testing.T) {
	var path string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = w.Write([]byte(`{"tag_name":"v0.3.0"}`))
	}))
	t.Cleanup(s.Close)
	for _, tt := range []struct{ prefix, version, want string }{
		{"v", "0.3.0", "v0.3.0"},
		{"v", "v0.3.0", "v0.3.0"},
		{"", "0.3.0", "0.3.0"},
	} {
		c := Client{Repo: "o/r", API: s.URL, TagPrefix: tt.prefix}
		if _, err := c.Version(context.Background(), tt.version); err != nil {
			t.Fatal(err)
		}
		if want := "/repos/o/r/releases/tags/" + tt.want; path != want {
			t.Errorf("prefix %q, version %s: asked %s, want %s", tt.prefix, tt.version, path, want)
		}
	}
}

func TestLatestCustomTagPrefix(t *testing.T) {
	files, pub := signed(t, "1.2.3", checksumsName, "%x  "+tool+"\n")
	c := server(t, "release-1.2.3", files)
	c.PublicKey, c.TagPrefix = pub, "release-"
	r, err := fetch(t, c, filepath.Join(t.TempDir(), "new"))
	if err != nil || r.Version != "1.2.3" {
		t.Fatalf("Latest = %q, Fetch = %v", r.Version, err)
	}
}

// The program is swapped in one step: dest is never moved aside when it can
// be overwritten, so there is no moment without it.
func TestReplaceDoesNotMoveDestAside(t *testing.T) {
	dir := t.TempDir()
	dest, staged := filepath.Join(dir, "tool"), filepath.Join(dir, "tool.new")
	if err := os.MkdirAll(filepath.Join(dest+".old", "in-the-way"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{dest: "old", staged: "new"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Replace(dest, staged); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "new" {
		t.Fatalf("dest = %q", got)
	}
}

func TestFetchNoPublicKeyDownloadsNothing(t *testing.T) {
	// An empty release would be "not signed" if it were looked at first.
	err := Client{}.Fetch(context.Background(), Release{}, tool, filepath.Join(t.TempDir(), "new"))
	if !errors.Is(err, ErrNoPublicKey) {
		t.Fatalf("Fetch = %v, want ErrNoPublicKey", err)
	}
}

func TestFetchUppercaseChecksum(t *testing.T) {
	files, pub := signed(t, "0.3.0", checksumsName, "%X  "+tool+"\n")
	c := server(t, "v0.3.0", files)
	c.PublicKey = pub
	if _, err := fetch(t, c, filepath.Join(t.TempDir(), "new")); err != nil {
		t.Fatal(err)
	}
}
