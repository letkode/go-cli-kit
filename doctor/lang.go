package doctor

import "github.com/letkode/go-cli-kit/i18n"

var tables = i18n.Tables{
	i18n.En: {"label.ok": "OK", "label.warn": "WARN", "label.error": "ERROR", "label.cause": "Cause", "label.fix": "Fix"},
	i18n.Es: {"label.ok": "OK", "label.warn": "AVISO", "label.error": "ERROR", "label.cause": "Causa", "label.fix": "Arreglo"},
}

var catalog = i18n.New(tables)

// LabelsFor returns the words of the text output in a language; an unknown language gets English.
func LabelsFor(l i18n.Lang) Labels {
	t := catalog.For(l)
	return Labels{OK: t.T("label.ok"), Warn: t.T("label.warn"), Error: t.T("label.error"), Cause: t.T("label.cause"), Fix: t.T("label.fix")}
}
