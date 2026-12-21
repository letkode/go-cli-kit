// Package doctor reports the findings of the checks of a command line tool.
// The checks and the exit codes belong to each tool.
package doctor

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// Status is the result of a check.
type Status string

// The possible results.
const (
	StatusOK    Status = "ok"
	StatusWarn  Status = "warn"
	StatusError Status = "error"
)

// Finding is the result of one check.
type Finding struct {
	Check   string `json:"check"`
	Status  Status `json:"status"`
	Message string `json:"message"`
	Cause   string `json:"cause,omitempty"`
	Fix     string `json:"fix,omitempty"`
}

// Labels are the words of the text output. Empty ones are in English.
type Labels struct{ OK, Warn, Error, Cause, Fix string }

// Report collects findings.
type Report struct{ Findings []Finding }

// OK adds a check that passed.
func (r *Report) OK(check, format string, args ...any) {
	r.Add(Finding{Check: check, Status: StatusOK, Message: fmt.Sprintf(format, args...)})
}

// Add adds a finding.
func (r *Report) Add(f Finding) { r.Findings = append(r.Findings, f) }

// Errors is how many findings are errors.
func (r *Report) Errors() int {
	n := 0
	for _, f := range r.Findings {
		if f.Status == StatusError {
			n++
		}
	}
	return n
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// WriteText writes one line per finding, followed by its cause and fix.
func (r *Report) WriteText(w io.Writer, l Labels) error {
	names := map[Status]string{StatusOK: or(l.OK, "OK"), StatusWarn: or(l.Warn, "WARN"), StatusError: or(l.Error, "ERROR")}
	cause, fix := or(l.Cause, "Cause")+":", or(l.Fix, "Fix")+":"
	width := max(utf8.RuneCountInString(cause), utf8.RuneCountInString(fix)) + 1
	column := 6
	for _, f := range r.Findings {
		column = max(column, utf8.RuneCountInString(or(names[f.Status], string(f.Status))))
	}
	indent := strings.Repeat(" ", column+1)
	var b strings.Builder
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "%-*s %s\n", column, or(names[f.Status], string(f.Status)), f.Message)
		if f.Cause != "" {
			fmt.Fprintf(&b, "%s%-*s%s\n", indent, width, cause, f.Cause)
		}
		if f.Fix != "" {
			fmt.Fprintf(&b, "%s%-*s%s\n", indent, width, fix, f.Fix)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// WriteJSON writes the findings as an indented array.
func (r *Report) WriteJSON(w io.Writer) error {
	findings := r.Findings
	if findings == nil {
		findings = []Finding{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(findings)
}
