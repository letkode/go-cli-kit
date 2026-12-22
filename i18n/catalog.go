package i18n

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Tables holds the messages of each language by key. English is the reference.
type Tables map[Lang]map[string]string

// Catalog translates messages.
type Catalog struct{ tables Tables }

// New builds a catalog from its tables.
func New(t Tables) *Catalog { return &Catalog{tables: t} }

// Translator translates into one language.
type Translator struct {
	c    *Catalog
	lang Lang
}

// For returns the translator of a language.
func (c *Catalog) For(l Lang) Translator { return Translator{c: c, lang: l} }

// T returns the message of a key, formatted with args. A message missing in the language is taken from
// English, and one missing there too is the key itself.
func (t Translator) T(key string, args ...any) string {
	msg, ok := t.c.tables[t.lang][key]
	if !ok {
		if msg, ok = t.c.tables[En][key]; !ok {
			return key
		}
	}
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

var verb = regexp.MustCompile(`%[-+# 0-9.*]*[a-zA-Z%]`)

func verbs(msg string) string {
	var out []string
	for _, v := range verb.FindAllString(msg, -1) {
		if v != "%%" {
			out = append(out, v)
		}
	}
	return strings.Join(out, " ")
}

// Parity lists the differences between the languages and English: keys that are missing or unknown, and
// messages whose format verbs do not match. A tool should test that it is empty.
func Parity(t Tables) []string {
	en, ok := t[En]
	if !ok {
		return []string{"en: table missing"}
	}
	var out []string
	for lang, table := range t {
		if lang == En {
			continue
		}
		for key, msg := range en {
			other, ok := table[key]
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("%s: missing %s", lang, key))
			case verbs(msg) != verbs(other):
				out = append(out, fmt.Sprintf("%s: %s: format verbs differ", lang, key))
			}
		}
		for key := range table {
			if _, ok := en[key]; !ok {
				out = append(out, fmt.Sprintf("%s: unknown %s", lang, key))
			}
		}
	}
	sort.Strings(out)
	return out
}
