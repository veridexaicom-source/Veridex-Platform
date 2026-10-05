package declarations

import "testing"

func TestSubjectsOverlap(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"foo.bar", "foo.bar", true},
		{"foo.bar", "foo.baz", false},
		{"foo.*", "foo.bar", true},
		{"foo.*", "foo.bar.baz", false},
		// ">" matches ONE or more tokens, so foo.> does NOT match the bare foo.
		{"foo.>", "foo", false},
		{"foo", "foo.>", false},
		{"foo.>", "foo.bar", true},
		{"foo.>", "foo.bar.baz", true},
		{"foo.*", "foo.>", true},
		{"foo.*", "foo.*.*", false},
		{">", "foo", true},
		{">", ">", true},
		{"foo.>", "bar.>", false},
		{"foo.*", "bar.*", false},
		{"$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>", "$JS.EVENT.ADVISORY.CONSUMER.MSG_TERMINATED.>", false},
		{"veridex.document.>", "veridex.document.document.quarantined", true},
		{"veridex.file.>", "veridex.folder.>", false},
	}
	for _, c := range cases {
		if got := subjectsOverlap(c.a, c.b); got != c.want {
			t.Errorf("subjectsOverlap(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
		if got := subjectsOverlap(c.b, c.a); got != c.want {
			t.Errorf("subjectsOverlap(%q, %q) = %v, want %v (symmetric)", c.b, c.a, got, c.want)
		}
	}
}

func TestPatternSubset(t *testing.T) {
	cases := []struct {
		a, b string // is a a subset of b?
		want bool
	}{
		{"foo.bar", "foo.>", true},
		{"foo.>", "foo.bar", false},
		{"foo.bar", "foo.*", true},
		{"foo.*", "foo.bar", false},
		// ">" needs one or more tokens: foo is NOT a subset of foo.>.
		{"foo", "foo.>", false},
		{"foo.>", "foo.>", true},
		{"foo.bar", "foo.bar", true},
		{"foo.bar", "foo.baz", false},
		{"veridex.document.document.quarantined", "veridex.document.>", true},
		{"veridex.document", "veridex.document.>", false},
	}
	for _, c := range cases {
		if got := patternSubset(c.a, c.b); got != c.want {
			t.Errorf("patternSubset(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestIsValidSubject(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"foo.bar", true},
		{"foo.*", true},
		{"foo.>", true},
		{">", true},
		{"*", true},
		{"$JS.EVENT.ADVISORY.>", true},
		{"", false},
		{"foo..bar", false},
		{"foo.>.bar", false},
		{"foo bar", false},
		{"foo.*bar", false},
	}
	for _, c := range cases {
		if got := isValidSubject(c.in); got != c.want {
			t.Errorf("isValidSubject(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
