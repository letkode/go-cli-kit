package i18n

import (
	"slices"
	"testing"
)

var tables = Tables{
	En: {"hello": "Hello, %s", "only.en": "only English"},
	Es: {"hello": "Hola, %s"},
}

func TestT(t *testing.T) {
	c := New(tables)
	for _, tt := range []struct {
		lang Lang
		key  string
		args []any
		want string
	}{
		{Es, "hello", []any{"Ana"}, "Hola, Ana"},
		{En, "hello", []any{"Ana"}, "Hello, Ana"},
		{Es, "only.en", nil, "only English"}, // falls back to English
		{Es, "nowhere", nil, "nowhere"},      // and then to the key
	} {
		if got := c.For(tt.lang).T(tt.key, tt.args...); got != tt.want {
			t.Errorf("%s %s = %q, want %q", tt.lang, tt.key, got, tt.want)
		}
	}
}

func TestTPercentWithoutArgs(t *testing.T) {
	c := New(Tables{En: {"k": "100% sure"}})
	if got := c.For(En).T("k"); got != "100% sure" {
		t.Errorf("T = %q", got)
	}
}

func TestParity(t *testing.T) {
	if got := Parity(Tables{En: {"a": "x %s"}, Es: {"a": "y %s"}}); got != nil {
		t.Errorf("equal tables: %v", got)
	}
	for name, tt := range map[string]struct {
		tables Tables
		want   []string
	}{
		"missing":    {Tables{En: {"a": "x"}, Es: {}}, []string{"es: missing a"}},
		"unknown":    {Tables{En: {}, Es: {"b": "x"}}, []string{"es: unknown b"}},
		"verbs":      {Tables{En: {"c": "x %s"}, Es: {"c": "y %d"}}, []string{"es: c: format verbs differ"}},
		"escaped %%": {Tables{En: {"c": "100%% %s"}, Es: {"c": "%s 100%%"}}, nil},
		"no English": {Tables{Es: {"a": "x"}}, []string{"en: table missing"}},
		"sorted":     {Tables{En: {"b": "", "a": ""}, Es: {}}, []string{"es: missing a", "es: missing b"}},
	} {
		if got := Parity(tt.tables); !slices.Equal(got, tt.want) {
			t.Errorf("%s: Parity = %v, want %v", name, got, tt.want)
		}
	}
}

func TestParityArgumentIndexes(t *testing.T) {
	// Spanish may reorder the arguments with explicit indexes...
	if got := Parity(Tables{En: {"a": "%s of %d"}, Es: {"a": "%[2]d de %[1]s"}}); got != nil {
		t.Errorf("reordered: %v", got)
	}
	// ...but an index that makes the verbs meet different arguments is a difference.
	want := []string{"es: a: format verbs differ"}
	if got := Parity(Tables{En: {"a": "%s of %d"}, Es: {"a": "%[1]d de %[2]s"}}); !slices.Equal(got, want) {
		t.Errorf("swapped verbs: %v", got)
	}
}

func TestParityLiteralPercent(t *testing.T) {
	if got := Parity(Tables{En: {"a": "50% off"}, Es: {"a": "50% de descuento"}}); got != nil {
		t.Errorf("literal %%: %v", got)
	}
}

func TestZeroTranslator(t *testing.T) {
	if got := (Translator{}).T("k"); got != "k" {
		t.Errorf("T = %q", got)
	}
}
