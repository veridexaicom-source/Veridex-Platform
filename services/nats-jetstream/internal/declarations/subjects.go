package declarations

import "strings"

// subjectsOverlap reports whether two NATS subject patterns share at least one
// concrete subject. NATS subject semantics: "." separates tokens, "*" matches
// exactly one token, and ">" (only ever the final token) matches zero or more
// tokens. This is the check the scope §2.4 requires: "No two streams may share
// a subject; the reconciler refuses a config where they overlap."
func subjectsOverlap(a, b string) bool {
	return tokensOverlap(strings.Split(a, "."), strings.Split(b, "."), 0, 0)
}

func tokensOverlap(ta, tb []string, i, j int) bool {
	for {
		// Both exhausted: identical concrete subject, or identical patterns.
		if i == len(ta) && j == len(tb) {
			return true
		}
		// A ">" matches zero or more tokens, so if either side still has one
		// pending, whatever remains on the other side (including nothing) is
		// matchable.
		if i < len(ta) && ta[i] == ">" {
			return true
		}
		if j < len(tb) && tb[j] == ">" {
			return true
		}
		// One exhausted and the other has only concrete/"*" tokens left: a "*"
		// needs exactly one token and a concrete token needs an equal token, so
		// there is no match.
		if i == len(ta) || j == len(tb) {
			return false
		}
		x, y := ta[i], tb[j]
		if x == "*" || y == "*" {
			i++
			j++
			continue
		}
		if x != y {
			return false
		}
		i++
		j++
	}
}
