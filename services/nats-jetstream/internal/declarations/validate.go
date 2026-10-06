package declarations

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/nats-io/nats.go"
)

// MaxFileStoreBytes is the per-server JetStream file-store budget declared in
// kubernetes/platform/messaging/nats/nats.yaml (jetstream.max_file_store: 8Gi).
// Every stream has num_replicas copies, so the sum of stream max_bytes must fit
// inside one server's store. Keep this in sync with nats.yaml.
const MaxFileStoreBytes int64 = 8 * 1024 * 1024 * 1024

// ValidateStreams enforces the static stream rules the scope §8 lists: unique,
// non-empty names; at least one subject; no subject overlap between any two
// streams; and the total max_bytes budget. It never touches NATS.
func ValidateStreams(streams []nats.StreamConfig) error {
	seen := make(map[string]bool, len(streams))
	var budget int64
	for i := range streams {
		s := &streams[i]
		if s.Name == "" {
			return fmt.Errorf("stream %d has empty name", i)
		}
		if seen[s.Name] {
			return fmt.Errorf("duplicate stream name %q", s.Name)
		}
		seen[s.Name] = true
		if len(s.Subjects) == 0 {
			return fmt.Errorf("stream %q declares no subjects", s.Name)
		}
		for _, subj := range s.Subjects {
			if !isValidSubject(subj) {
				return fmt.Errorf("stream %q subject %q is not a valid NATS subject", s.Name, subj)
			}
		}
		if s.Replicas < 1 {
			return fmt.Errorf("stream %q num_replicas must be >= 1, got %d", s.Name, s.Replicas)
		}
		if s.MaxBytes < 0 {
			return fmt.Errorf("stream %q max_bytes must be >= 0, got %d", s.Name, s.MaxBytes)
		}
		budget += s.MaxBytes
	}

	for i := range streams {
		for j := i + 1; j < len(streams); j++ {
			a, b := &streams[i], &streams[j]
			for _, sa := range a.Subjects {
				for _, sb := range b.Subjects {
					if subjectsOverlap(sa, sb) {
						return fmt.Errorf("streams %q and %q overlap on subjects %q and %q", a.Name, b.Name, sa, sb)
					}
				}
			}
		}
	}

	if budget > MaxFileStoreBytes {
		return fmt.Errorf("total stream max_bytes %d exceeds per-server file store %d", budget, MaxFileStoreBytes)
	}
	return nil
}

// ValidateConsumers checks each consumer against its owning stream.
func ValidateConsumers(consumers []ConsumerDecl, streams []nats.StreamConfig) error {
	byName := make(map[string]*nats.StreamConfig, len(streams))
	for i := range streams {
		byName[streams[i].Name] = &streams[i]
	}
	seen := make(map[string]bool, len(consumers))
	for i := range consumers {
		c := &consumers[i]
		if c.Stream == "" || c.Durable == "" {
			return fmt.Errorf("consumer %d must set stream and durable_name", i)
		}
		key := c.Stream + "/" + c.Durable
		if seen[key] {
			return fmt.Errorf("duplicate consumer %q", key)
		}
		seen[key] = true
		st, ok := byName[c.Stream]
		if !ok {
			return fmt.Errorf("consumer %q references unknown stream %q", c.Durable, c.Stream)
		}
		if c.AckPolicy == nats.AckExplicitPolicy && c.AckWait <= 0 {
			return fmt.Errorf("consumer %q explicit ack requires a positive ack_wait", c.Durable)
		}
		if c.FilterSubject == "" {
			continue // no filter: consumes the whole stream
		}
		if !isValidSubject(c.FilterSubject) {
			return fmt.Errorf("consumer %q filter_subject %q is not a valid NATS subject", c.Durable, c.FilterSubject)
		}
		if !subjectCoveredBy(c.FilterSubject, st.Subjects) {
			return fmt.Errorf("consumer %q filter %q is not covered by stream %q subjects", c.Durable, c.FilterSubject, c.Stream)
		}
	}
	return nil
}

// subjectCoveredBy reports whether every concrete subject matched by needle is
// also matched by at least one pattern in haystack.
func subjectCoveredBy(needle string, haystack []string) bool {
	for _, h := range haystack {
		if patternSubset(needle, h) {
			return true
		}
	}
	return false
}

// patternSubset reports whether every concrete subject matching a also matches b.
func patternSubset(a, b string) bool {
	pa, pb := parseSubjectPattern(a), parseSubjectPattern(b)
	if !pa.exact && pb.exact {
		return false // a is unbounded in length, b is bounded
	}
	if pa.exact && pb.exact && pa.minLen != pb.minLen {
		return false
	}
	if pb.minLen > pa.minLen {
		return false // b demands more tokens than a can supply
	}
	for k := 0; k < min(len(pa.toks), len(pb.toks)); k++ {
		if pb.toks[k] != "*" && pa.toks[k] != pb.toks[k] {
			return false
		}
	}
	return true
}

// isValidSubject performs a minimal NATS subject validation sufficient for our
// declarations: non-empty, no empty tokens, no whitespace, and ">" only as the
// final token.
func isValidSubject(subject string) bool {
	if subject == "" {
		return false
	}
	if strings.IndexFunc(subject, unicode.IsSpace) >= 0 {
		return false
	}
	tokens := strings.Split(subject, ".")
	for i, t := range tokens {
		if t == "" {
			return false
		}
		if t == ">" && i != len(tokens)-1 {
			return false
		}
		if t != ">" && t != "*" && strings.Contains(t, "*") {
			return false // "*" must stand alone as a token
		}
	}
	return true
}
