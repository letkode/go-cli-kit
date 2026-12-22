package userconfig

import (
	"os"
	"path/filepath"
	"runtime"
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

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A key of the same name in another table is not ours to change.
func TestSetLanguageLeavesArrayTablesAlone(t *testing.T) {
	path := write(t, "[ui]\ncolor = true\n\n[[profiles]]\nlanguage = \"theirs\"\n")
	if err := SetLanguage(path, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if want := "[ui]\nlanguage = \"es\"\ncolor = true\n\n[[profiles]]\nlanguage = \"theirs\"\n"; readFile(t, path) != want {
		t.Errorf("file = %q", readFile(t, path))
	}
}

func TestSetLanguageQuotedKey(t *testing.T) {
	path := write(t, "[ui]\n\"language\" = \"en\"\n")
	if err := SetLanguage(path, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if s, err := Load(path); err != nil || s.Language != "es" {
		t.Errorf("Load = %+v, %v", s, err)
	}
}

// When the edit would not produce a file that Load reads back with the new language, nothing is written.
func TestSetLanguageRefusesWhatItCannotEdit(t *testing.T) {
	for name, content := range map[string]string{
		"dotted key":   "ui.language = \"en\"\n",
		"inline table": "ui = { language = \"en\" }\n",
		"in a string":  "[notes]\ntext = \"\"\"\n[ui]\nlanguage = \"x\"\n\"\"\"\n[ui]\nlanguage = \"en\"\n",
	} {
		path := write(t, content)
		err := SetLanguage(path, i18n.Es)
		if name == "in a string" {
			// still valid TOML: either edited correctly or refused, but never wrong
			if s, lerr := Load(path); err == nil && (lerr != nil || s.Language != "es") {
				t.Errorf("%s: saved but Load = %+v, %v", name, s, lerr)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: no error", name)
		}
		if readFile(t, path) != content {
			t.Errorf("%s: the file changed: %q", name, readFile(t, path))
		}
	}
}

func TestSetLanguageKeepsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix permissions")
	}
	path := write(t, "[ui]\nlanguage = \"en\"\n")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SetLanguage(path, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", fi.Mode().Perm())
	}
}

func TestSetLanguageFollowsSymlink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "dotfiles.toml"), filepath.Join(dir, "config.toml")
	if err := os.WriteFile(target, []byte("[ui]\nlanguage = \"en\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks not available:", err)
	}
	if err := SetLanguage(link, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Error("the link was replaced by a file")
	}
	if got := readFile(t, target); got != "[ui]\nlanguage = \"es\"\n" {
		t.Errorf("target = %q", got)
	}
}

func TestSetLanguageKeepsLineEndingsAndIndent(t *testing.T) {
	path := write(t, "[ui]\r\n  language = \"en\"\r\ncolor = true\r\n")
	if err := SetLanguage(path, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if want := "[ui]\r\n  language = \"es\"\r\ncolor = true\r\n"; readFile(t, path) != want {
		t.Errorf("replace: %q", readFile(t, path))
	}
	path = write(t, "[keys]\r\nx = 1\r\n")
	if err := SetLanguage(path, i18n.Es); err != nil {
		t.Fatal(err)
	}
	if want := "[keys]\r\nx = 1\r\n\r\n[ui]\r\nlanguage = \"es\"\r\n"; readFile(t, path) != want {
		t.Errorf("append: %q", readFile(t, path))
	}
}

func TestSetLanguageRejectsUnsupported(t *testing.T) {
	path := write(t, "[ui]\nlanguage = \"en\"\n")
	for _, l := range []i18n.Lang{"", "fr"} {
		if err := SetLanguage(path, l); err == nil {
			t.Errorf("%q accepted", l)
		}
	}
	if readFile(t, path) != "[ui]\nlanguage = \"en\"\n" {
		t.Error("the file changed")
	}
}

func TestPathIgnoresRelativeXDG(t *testing.T) {
	got, err := pathFor("linux", func(k string) string {
		return map[string]string{"XDG_CONFIG_HOME": "relative/dir"}[k]
	}, "/home/ana", "tool")
	if err != nil || got != "/home/ana/.config/tool/config.toml" {
		t.Errorf("pathFor = %q, %v", got, err)
	}
}
