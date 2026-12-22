//go:build windows

package i18n

import "syscall"

// osLang is the display language of Windows ("en" or "es"), which is not the regional format of the user.
func osLang() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	switch id & 0x3ff { // the primary language of the LANGID
	case 0x09:
		return "en"
	case 0x0a:
		return "es"
	}
	return ""
}
