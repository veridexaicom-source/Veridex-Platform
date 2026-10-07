package outbox

// Subject and permission check (plan D9, EG11). Every subject a service can
// write must map to exactly one declared stream, appear in that service's NATS
// user publish list, and appear in no other user's publish list. It reads the
// committed declarations in services/nats-jetstream/declarations, so the check
// fails in CI before a relay meets a missing stream or a refused publish at
// runtime.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// StreamDecl is the part of a stream declaration the check needs.
type StreamDecl struct {
	Name     string   `json:"name"`
	Subjects []string `json:"subjects"`
}

// UserDecl is the part of a NATS user declaration the check needs.
type UserDecl struct {
	User    string   `json:"user"`
	Publish []string `json:"publish"`
}

// LoadDeclarations reads streams/*.json and users/*.json under dir.
func LoadDeclarations(dir string) ([]StreamDecl, []UserDecl, error) {
	var streams []StreamDecl
	var users []UserDecl
	read := func(sub string, each func([]byte, string) error) error {
		files, err := filepath.Glob(filepath.Join(dir, sub, "*.json"))
		if err != nil {
			return err
		}
		sort.Strings(files)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			if err := each(b, f); err != nil {
				return err
			}
		}
		return nil
	}
	err := read("streams", func(b []byte, f string) error {
		var s StreamDecl
		if err := json.Unmarshal(b, &s); err != nil || s.Name == "" {
			return fmt.Errorf("outbox: stream declaration %s: %v", f, err)
		}
		streams = append(streams, s)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	err = read("users", func(b []byte, f string) error {
		var u UserDecl
		if err := json.Unmarshal(b, &u); err != nil || u.User == "" {
			return fmt.Errorf("outbox: user declaration %s: %v", f, err)
		}
		users = append(users, u)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if len(streams) == 0 {
		return nil, nil, fmt.Errorf("outbox: no stream declarations under %s", dir)
	}
	return streams, users, nil
}

// subjectMatches reports whether the concrete subject matches a NATS pattern:
// "*" matches exactly one token, a final ">" matches one or more tokens.
func subjectMatches(pattern, subject string) bool {
	p := strings.Split(pattern, ".")
	s := strings.Split(subject, ".")
	for i, tok := range p {
		if tok == ">" {
			return i == len(p)-1 && len(s) > i
		}
		if i >= len(s) {
			return false
		}
		if tok != "*" && tok != s[i] {
			return false
		}
	}
	return len(p) == len(s)
}

func matchesAny(patterns []string, subject string) bool {
	for _, p := range patterns {
		if subjectMatches(p, subject) {
			return true
		}
	}
	return false
}

// CheckSubjects returns one error listing every violation, or nil.
func CheckSubjects(subjects []string, user string, streams []StreamDecl, users []UserDecl) error {
	var problems []string
	var self *UserDecl
	for i := range users {
		if users[i].User == user {
			self = &users[i]
		}
	}
	if self == nil {
		problems = append(problems, fmt.Sprintf("NATS user %q is not declared", user))
	}
	for _, subj := range subjects {
		if strings.ContainsAny(subj, "*>") || !strings.HasPrefix(subj, "veridex.") {
			problems = append(problems, fmt.Sprintf("%s: not a concrete veridex.* subject", subj))
			continue
		}
		var in []string
		for _, s := range streams {
			if matchesAny(s.Subjects, subj) {
				in = append(in, s.Name)
			}
		}
		switch len(in) {
		case 0:
			problems = append(problems, fmt.Sprintf("%s: no declared stream holds it", subj))
		case 1:
		default:
			problems = append(problems, fmt.Sprintf("%s: held by %d streams %v", subj, len(in), in))
		}
		if self != nil && !matchesAny(self.Publish, subj) {
			problems = append(problems, fmt.Sprintf("%s: not in user %q's publish list", subj, user))
		}
		for _, u := range users {
			if u.User != user && matchesAny(u.Publish, subj) {
				problems = append(problems, fmt.Sprintf("%s: also publishable by user %q", subj, u.User))
			}
		}
	}
	if len(problems) > 0 {
		return errors.New("outbox subject check:\n  " + strings.Join(problems, "\n  "))
	}
	return nil
}
