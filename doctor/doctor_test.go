package doctor

import (
	"bytes"
	"testing"
)

func sample() *Report {
	r := &Report{}
	r.OK("bw", "bw %s", "1.0")
	r.Add(Finding{Check: "agent", Status: StatusError, Message: "sin agente", Cause: "cerrado", Fix: "ábralo"})
	return r
}

func text(t *testing.T, l Labels) string {
	t.Helper()
	var b bytes.Buffer
	if err := sample().WriteText(&b, l); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestWriteTextSpanish(t *testing.T) {
	got := text(t, Labels{Warn: "AVISO", Cause: "Causa", Fix: "Arreglo"})
	want := "OK     bw 1.0\nERROR  sin agente\n       Causa:   cerrado\n       Arreglo: ábralo\n"
	if got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestWriteTextDefaults(t *testing.T) {
	want := "OK     bw 1.0\nERROR  sin agente\n       Cause: cerrado\n       Fix:   ábralo\n"
	if got := text(t, Labels{}); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestJSON(t *testing.T) {
	r := sample()
	var b bytes.Buffer
	if err := r.WriteJSON(&b); err != nil {
		t.Fatal(err)
	}
	want := `[
  {
    "check": "bw",
    "status": "ok",
    "message": "bw 1.0"
  },
  {
    "check": "agent",
    "status": "error",
    "message": "sin agente",
    "cause": "cerrado",
    "fix": "ábralo"
  }
]
`
	if b.String() != want {
		t.Fatalf("json = %s", b.String())
	}
	if r.Errors() != 1 {
		t.Errorf("Errors() = %d", r.Errors())
	}
}

func TestEmptyJSON(t *testing.T) {
	var b bytes.Buffer
	if err := (&Report{}).WriteJSON(&b); err != nil || b.String() != "[]\n" {
		t.Fatalf("json = %q, %v", b.String(), err)
	}
}

func TestWriteTextLongLabelAndUnknownStatus(t *testing.T) {
	r := &Report{}
	r.Add(Finding{Status: StatusWarn, Message: "m", Fix: "f"})
	r.Add(Finding{Status: "skip", Message: "n"})
	var b bytes.Buffer
	if err := r.WriteText(&b, Labels{Warn: "WARNING"}); err != nil {
		t.Fatal(err)
	}
	want := "WARNING m\n        Fix:   f\nskip    n\n"
	if b.String() != want {
		t.Fatalf("text = %q, want %q", b.String(), want)
	}
}
