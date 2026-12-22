// Package i18n picks the language of a command line tool and translates its messages.
package i18n

import "strings"

// Lang is a supported language.
type Lang string

// The supported languages.
const (
	En Lang = "en"
	Es Lang = "es"
)

// Parse reads a language from a locale name such as "es_CO.UTF-8" or "ES-419".
// It reports false for "C", "POSIX", an empty value and unsupported languages.
func Parse(s string) (Lang, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, ".@"); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexAny(s, "_-"); i >= 0 {
		s = s[:i]
	}
	switch Lang(s) {
	case En, Es:
		return Lang(s), true
	}
	return "", false
}

// SystemLang is the locale of the system: LC_ALL, LC_MESSAGES or LANG, in that order, and then the
// language of the user in the operating system (only known on Windows).
func SystemLang(getenv func(string) string) string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := getenv(name); v != "" {
			return v
		}
	}
	return osLang()
}

// Resolve applies the order: the environment variable of the tool, the saved preference, the language
// of the system and English. A value that is not a supported language is skipped.
func Resolve(env, saved, system string) Lang {
	for _, v := range []string{env, saved, system} {
		if l, ok := Parse(v); ok {
			return l
		}
	}
	return En
}
