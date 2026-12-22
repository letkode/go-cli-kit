package i18n

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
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
//
// With no args the message is returned as is, so write a literal percent sign as "%"; with args it goes
// through fmt.Sprintf, so write it as "%%".
func (t Translator) T(key string, args ...any) string {
	if t.c == nil {
		return key
	}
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

// verb matches a format verb with an optional explicit argument index, like %s or %[2]d. A percent sign
// followed by a space ("50% off") is not a verb.
var verb = regexp.MustCompile(`%(?:\[(\d+)\])?[-+#0-9.*]*([a-zA-Z%])`)

// verbs lists the verbs of a message with the argument each one takes, so a translation may reorder them.
func verbs(msg string) string {
	var out []string
	arg := 1
	for _, m := range verb.FindAllStringSubmatch(msg, -1) {
		if m[2] == "%" {
			continue
		}
		if m[1] != "" {
			arg, _ = strconv.Atoi(m[1])
		}
		out = append(out, fmt.Sprintf("%d:%s", arg, m[2]))
		arg++
	}
	sort.Strings(out)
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
