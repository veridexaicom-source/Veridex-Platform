package declarations

import "strings"

// subjectPattern is a NATS subject pattern reduced to a length model. The
// constraint tokens hold every token except a trailing ">". A ">" matches ONE
// OR MORE tokens (nats-server sublist.go matchLiteral; the NATS docs state it
// outright), so "a.>" has minLen 2 and no exact length; a pattern without ">"
// is exact and minLen == len(toks).
type subjectPattern struct {
	toks   []string
	minLen int
	exact  bool
}

func parseSubjectPattern(s string) subjectPattern {
	t := strings.Split(s, ".")
	if len(t) > 0 && t[len(t)-1] == ">" {
		return subjectPattern{toks: t[:len(t)-1], minLen: len(t), exact: false}
	}
	return subjectPattern{toks: t, minLen: len(t), exact: true}
}

// subjectsOverlap reports whether two subject patterns share at least one
// concrete subject. "." separates tokens, "*" matches exactly one token, and
// ">" (only ever the final token) matches one or more tokens.
func subjectsOverlap(a, b string) bool {
	pa, pb := parseSubjectPattern(a), parseSubjectPattern(b)
	// A fixed pattern whose length is below the other's minimum cannot be
	// matched by that other pattern's trailing ">".
	if pa.exact && len(pa.toks) < pb.minLen {
		return false
	}
	if pb.exact && len(pb.toks) < pa.minLen {
		return false
	}
	for k := 0; k < min(len(pa.toks), len(pb.toks)); k++ {
		if pa.toks[k] != "*" && pb.toks[k] != "*" && pa.toks[k] != pb.toks[k] {
			return false
		}
	}
	return true
}
