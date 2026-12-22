package doctor

import (
	"testing"

	"github.com/letkode/go-cli-kit/i18n"
)

func TestLabelsFor(t *testing.T) {
	if got, want := LabelsFor(i18n.En), (Labels{OK: "OK", Warn: "WARN", Error: "ERROR", Cause: "Cause", Fix: "Fix"}); got != want {
		t.Errorf("en = %+v", got)
	}
	if got, want := LabelsFor(i18n.Es), (Labels{OK: "OK", Warn: "AVISO", Error: "ERROR", Cause: "Causa", Fix: "Arreglo"}); got != want {
		t.Errorf("es = %+v", got)
	}
	if got := LabelsFor("fr"); got != LabelsFor(i18n.En) {
		t.Errorf("unknown language = %+v, want English", got)
	}
}

func TestTablesParity(t *testing.T) {
	if diff := i18n.Parity(tables); diff != nil {
		t.Fatal(diff)
	}
}
