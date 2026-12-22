package userconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/go-cli-kit/i18n"
)

func TestPathFor(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(k string) string { return vars[k] }
	}
	for name, tt := range map[string]struct {
		goos, home, want string
		vars             map[string]string
	}{
		"linux home":  {"linux", "/home/ana", "/home/ana/.config/tool/config.toml", nil},
		"linux xdg":   {"linux", "/home/ana", "/x/tool/config.toml", map[string]string{"XDG_CONFIG_HOME": "/x"}},
		"macos":       {"darwin", "/Users/ana", "/Users/ana/.config/tool/config.toml", nil},
		"windows":     {"windows", `C:\Users\ana`, `C:\Users\ana\AppData\Roaming` + `\tool\config.toml`, map[string]string{"APPDATA": `C:\Users\ana\AppData\Roaming`}},
		"windows xdg": {"windows", `C:\Users\ana`, `C:\Users\ana\AppData\Roaming` + `\tool\config.toml`, map[string]string{"APPDATA": `C:\Users\ana\AppData\Roaming`, "XDG_CONFIG_HOME": "/x"}},
	} {
		got, err := pathFor(tt.goos, env(tt.vars), tt.home, "tool")
		if err != nil || got != tt.want {
			t.Errorf("%s: pathFor = %q, %v; want %q", name, got, err, tt.want)
		}
	}
	if got, err := Path("tool", "/custom.toml"); err != nil || got != "/custom.toml" {
		t.Errorf("override: %q, %v", got, err)
	}
}

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tool", "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	if s, err := Load(filepath.Join(t.TempDir(), "none.toml")); err != nil || s != (Settings{}) {
		t.Errorf("missing file: %+v, %v", s, err)
	}
	if s, err := Load(write(t, "[ui]\nlanguage = \"es\"\n")); err != nil || s.Language != "es" {
		t.Errorf("language: %+v, %v", s, err)
	}
	other := "[bitwarden]\nserver = \"\"\n\n[keys]\ndefault_key = \"x\"\npub_dirs = [\"auto\"]\n\n[ui]\nlanguage = \"en\"\nunknown = 3\n"
	if s, err := Load(write(t, other)); err != nil || s.Language != "en" {
		t.Errorf("other keys: %+v, %v", s, err)
	}
	if _, err := Load(write(t, "[ui\n")); err == nil {
		t.Error("invalid TOML accepted")
	}
}

func TestSetLanguage(t *testing.T) {
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }
	// a file that does not exist is created
	path := filepath.Join(t.TempDir(), "new", "config.toml")
	if err := SetLanguage(path, i18n.Es); err != nil || read(path) != "[ui]\nlanguage = \"es\"\n" {
		t.Errorf("create: %v, %q", err, read(path))
	}
	// comments and other sections are kept, [ui] is added at the end
	path = write(t, "# my settings\n[keys]\ndefault_key = \"x\" # main\n")
	if err := SetLanguage(path, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if want := "# my settings\n[keys]\ndefault_key = \"x\" # main\n\n[ui]\nlanguage = \"es\"\n"; read(path) != want {
		t.Errorf("append: %q", read(path))
	}
	// only the language line changes
	path = write(t, "[ui]\n# the language\nlanguage = \"en\" # was English\ncolor = true\n\n[keys]\nlanguage = \"not mine\"\n")
	if err := SetLanguage(path, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if want := "[ui]\n# the language\nlanguage = \"es\"\ncolor = true\n\n[keys]\nlanguage = \"not mine\"\n"; read(path) != want {
		t.Errorf("replace: %q", read(path))
	}
	// [ui] without language gets it below the header
	path = write(t, "[ui]\ncolor = true\n")
	if err := SetLanguage(path, i18n.En); err != nil {
		t.Fatal(err)
	}
	if want := "[ui]\nlanguage = \"en\"\ncolor = true\n"; read(path) != want {
		t.Errorf("insert: %q", read(path))
	}
	// no temporary file is left
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range entries {
		if strings.Contains(e.Name(), "tmp") {
			t.Errorf("left behind: %s", e.Name())
		}
	}
}
