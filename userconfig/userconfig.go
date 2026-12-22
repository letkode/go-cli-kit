// Package userconfig finds and reads the personal config.toml of a tool.
package userconfig

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/letkode/go-cli-kit/i18n"
)

// Path is the config file of a tool: override when it is not empty, %APPDATA%\<tool>\config.toml on
// Windows and ~/.config/<tool>/config.toml (or under $XDG_CONFIG_HOME) elsewhere.
func Path(tool, override string) (string, error) {
	if override != "" {
		return override, nil
	}
	home, _ := os.UserHomeDir()
	return pathFor(runtime.GOOS, os.Getenv, home, tool)
}

func pathFor(goos string, getenv func(string) string, home, tool string) (string, error) {
	if goos == "windows" {
		appData := getenv("APPDATA")
		if appData == "" {
			return "", errors.New("APPDATA is not set")
		}
		return appData + `\` + tool + `\config.toml`, nil
	}
	dir := getenv("XDG_CONFIG_HOME")
	if !strings.HasPrefix(dir, "/") { // the XDG specification says to ignore a relative path
		if home == "" {
			return "", errors.New("cannot find the home directory")
		}
		dir = path.Join(home, ".config")
	}
	return path.Join(dir, tool, "config.toml"), nil
}

// Settings are the values of the file that every tool shares.
type Settings struct {
	Language string // [ui] language
}

// Load reads the settings. A file that does not exist gives empty settings; keys it does not know are ignored.
func Load(path string) (Settings, error) {
	var doc struct {
		UI struct {
			Language string `toml:"language"`
		} `toml:"ui"`
	}
	if _, err := toml.DecodeFile(path, &doc); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Settings{}, nil
		}
		return Settings{}, fmt.Errorf("read %s: %w", path, err)
	}
	return Settings{Language: doc.UI.Language}, nil
}

var (
	arrayTable = regexp.MustCompile(`^\s*\[\[`)
	section    = regexp.MustCompile(`^\s*\[([^\[\]]*)\]`)
	key        = regexp.MustCompile(`^\s*["']?language["']?\s*=`)
)

// SetLanguage saves [ui] language. The file is created when missing; otherwise only that line changes,
// and the rest of the file, comments included, is kept.
func SetLanguage(path string, lang i18n.Lang) error {
	if _, ok := i18n.Parse(string(lang)); !ok {
		return fmt.Errorf("unsupported language %q", lang)
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved // write the file the link points to, not the link
	}
	data, err := os.ReadFile(path) //nolint:gosec // the config file of the tool
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	content := edit(string(data), fmt.Sprintf("language = %q", string(lang)))
	// The edit is line based: check that the file says what we meant before replacing it.
	var doc struct {
		UI struct {
			Language string `toml:"language"`
		} `toml:"ui"`
	}
	if _, err := toml.Decode(content, &doc); err != nil || doc.UI.Language != string(lang) {
		return fmt.Errorf("cannot edit [ui] language in %s: set it by hand", path)
	}
	return writeAtomic(path, content)
}

func edit(text, line string) string {
	if text == "" {
		return "[ui]\n" + line + "\n"
	}
	nl := "\n"
	if strings.Contains(text, "\r\n") {
		nl = "\r\n" // keep the line endings of the file
	}
	lines := strings.Split(strings.TrimSuffix(text, nl), nl)
	inUI, header := false, -1
	for i, l := range lines {
		if arrayTable.MatchString(l) {
			inUI = false
			continue
		}
		if m := section.FindStringSubmatch(l); m != nil {
			inUI = strings.TrimSpace(m[1]) == "ui"
			if inUI {
				header = i
			}
			continue
		}
		if inUI && key.MatchString(l) {
			lines[i] = l[:len(l)-len(strings.TrimLeft(l, " \t"))] + line // keep the indentation
			return strings.Join(lines, nl) + nl
		}
	}
	if header >= 0 {
		out := append(append(append([]string{}, lines[:header+1]...), line), lines[header+1:]...)
		return strings.Join(out, nl) + nl
	}
	return strings.Join(lines, nl) + nl + nl + "[ui]" + nl + line + nl
}

func writeAtomic(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // a config folder
		return err
	}
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm() // keep what the person chose, e.g. 0600
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op once renamed
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil { //nolint:gosec // a config file
		return err
	}
	return os.Rename(tmp.Name(), path)
}
