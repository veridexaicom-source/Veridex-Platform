package declarations

import (
	"testing"

	"github.com/nats-io/nats-server/v2/server"
)

// TestSubsetVsServer compares patternSubset with the server's own
// authoritative implementation.
func TestSubsetVsServer(t *testing.T) {
	cases := []struct{ a, b string }{
		{"foo", "foo.>"},
		{"foo", "foo.*"},
		{"foo.*", "foo.>"},
		{"foo.>", "foo.>"},
		{"veridex.document", "veridex.document.>"},
		{"veridex.document.document.quarantined", "veridex.document.>"},
		{"foo.bar", "foo.>"},
	}
	for _, c := range cases {
		ours := patternSubset(c.a, c.b)
		theirs := server.SubjectMatchesFilter(c.a, c.b)
		t.Logf("patternSubset(%q,%q)=%v  server.SubjectMatchesFilter=%v  MISMATCH=%v", c.a, c.b, ours, theirs, ours != theirs)
	}
	// overlap check false positive
	t.Logf("subjectsOverlap(\"veridex.document\", \"veridex.document.>\")=%v", subjectsOverlap("veridex.document", "veridex.document.>"))
	// consumer filter that matches nothing yet passes validation
	st := []struct{}{}
	_ = st
}
