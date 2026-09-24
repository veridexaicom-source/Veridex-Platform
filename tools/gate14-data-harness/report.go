package main

import (
	"fmt"
	"strings"
	"time"
)

// report is one check's record: what the harness did, every PASS clause it
// judged, and the unedited output of every worker step and SQL call.
type report struct {
	Check       string
	Title       string
	Class       []string
	blocked     string
	failed      string
	Assertions  []assertion
	Log         []string
	Raw         []string
	Limitations []string
	Identity    string
	started     time.Time
	now         func() time.Time
}

type assertion struct {
	Name   string
	Pass   bool
	Detail string
}

func newReport(check, title string, class []string, now func() time.Time) *report {
	return &report{Check: check, Title: title, Class: class, now: now, started: now()}
}

func (r *report) logf(format string, a ...any) {
	r.Log = append(r.Log, r.now().UTC().Format("15:04:05.000Z")+" "+fmt.Sprintf(format, a...))
}

func (r *report) raw(label, body string) {
	r.Raw = append(r.Raw, fmt.Sprintf("--- %s ---\n%s", label, strings.TrimRight(body, "\n")))
}

// assert records one PASS clause of the acceptance spec.
func (r *report) assert(name string, pass bool, detail string, a ...any) {
	d := fmt.Sprintf(detail, a...)
	r.Assertions = append(r.Assertions, assertion{Name: name, Pass: pass, Detail: d})
	verdict := "PASS"
	if !pass {
		verdict = "FAIL"
	}
	r.logf("assert %s: %s (%s)", verdict, name, d)
}

// block marks the check BLOCKED: it could not be carried out. The first
// reason wins.
func (r *report) block(format string, a ...any) {
	if r.blocked == "" {
		r.blocked = fmt.Sprintf(format, a...)
		r.logf("BLOCKED: %s", r.blocked)
	}
}

// fail marks the check FAIL for a reason that is not one of its assertions,
// e.g. a step that errored after the check had started changing things.
func (r *report) fail(format string, a ...any) {
	if r.failed == "" {
		r.failed = fmt.Sprintf(format, a...)
		r.logf("FAIL: %s", r.failed)
	}
}

func (r *report) limit(format string, a ...any) {
	r.Limitations = append(r.Limitations, fmt.Sprintf(format, a...))
}

// Result is PASS only when nothing blocked or failed the run and at least
// one assertion was made and every assertion passed. FAIL outranks BLOCKED:
// a check that has already failed a clause is not rescued by a later block.
func (r *report) Result() string {
	anyFail := r.failed != ""
	for _, a := range r.Assertions {
		if !a.Pass {
			anyFail = true
		}
	}
	switch {
	case anyFail:
		return "FAIL"
	case r.blocked != "":
		return "BLOCKED"
	case len(r.Assertions) == 0:
		return "BLOCKED"
	default:
		return "PASS"
	}
}

func (r *report) Reason() string {
	if r.failed != "" {
		return r.failed
	}
	for _, a := range r.Assertions {
		if !a.Pass {
			return a.Name
		}
	}
	if r.blocked != "" {
		return r.blocked
	}
	if len(r.Assertions) == 0 {
		return "no assertion was evaluated"
	}
	return ""
}

func exitCode(result string) int {
	return map[string]int{"PASS": 0, "FAIL": 1, "BLOCKED": 2}[result]
}
