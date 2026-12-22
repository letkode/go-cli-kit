//go:build windows

package i18n

import "testing"

func TestOSLangIsUILanguage(t *testing.T) {
	switch got := osLang(); got {
	case "", "en", "es":
	default:
		t.Errorf("osLang = %q", got)
	}
}
