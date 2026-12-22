package i18n

import "testing"

func TestParse(t *testing.T) {
	for in, want := range map[string]Lang{
		"es": Es, "es_CO.UTF-8": Es, "ES-419": Es, "es@euro": Es,
		"en_US.UTF-8": En, "EN": En,
	} {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "C", "POSIX", "fr_FR"} {
		if got, ok := Parse(in); ok {
			t.Errorf("Parse(%q) = %q, want no language", in, got)
		}
	}
}

func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestSystemLang(t *testing.T) {
	all := map[string]string{"LC_ALL": "es_CL.UTF-8", "LC_MESSAGES": "en_US", "LANG": "fr_FR"}
	if got := SystemLang(env(all)); got != "es_CL.UTF-8" {
		t.Errorf("LC_ALL should win, got %q", got)
	}
	delete(all, "LC_ALL")
	if got := SystemLang(env(all)); got != "en_US" {
		t.Errorf("LC_MESSAGES should win over LANG, got %q", got)
	}
	if got := SystemLang(env(map[string]string{"LANG": "es_CL.UTF-8"})); got != "es_CL.UTF-8" {
		t.Errorf("LANG = %q", got)
	}
	// With no variable it falls back to the operating system, which may or may not know a language.
	_ = SystemLang(env(nil))
}

func TestResolve(t *testing.T) {
	for _, tt := range []struct {
		env, saved, system string
		want               Lang
	}{
		{"es", "en", "en", Es},
		{"", "es", "en_US", Es},
		{"", "", "es_CO.UTF-8", Es},
		{"", "", "", En},
		{"fr", "es", "", Es},
		{"", "", "C", En},
		{"", "fr", "es_CO", Es},
		{"fr", "fr", "fr", En},
	} {
		if got := Resolve(tt.env, tt.saved, tt.system); got != tt.want {
			t.Errorf("Resolve(%q, %q, %q) = %q, want %q", tt.env, tt.saved, tt.system, got, tt.want)
		}
	}
}
