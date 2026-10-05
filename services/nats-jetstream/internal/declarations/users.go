package declarations

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/nats-io/nats.go"
)

// ReconcilerUser is the NATS user the reconciler CronJob runs as. It is the
// only user with stream/consumer management rights, and those rights are
// generated from the declared streams and consumers so they stay exact as
// declarations change (scope §2.4 rule 3).
const ReconcilerUser = "reconciler"

// UserDecl is a NATS user declaration. The password is never in Git: the
// generator emits "$NATS_<USER>_PASSWORD" and an operator seals the real value
// into the nats-users Secret with SOPS + age.
type UserDecl struct {
	User      string   `json:"user"`
	Publish   []string `json:"publish"`
	Subscribe []string `json:"subscribe"`
}

// NATSUser is one entry of the nats.conf accounts.APP.users array.
type NATSUser struct {
	User        string          `json:"user"`
	Password    string          `json:"password"`
	Permissions NATSPermissions `json:"permissions"`
}

type NATSPermissions struct {
	Publish   NATSAllow `json:"publish"`
	Subscribe NATSAllow `json:"subscribe"`
}

type NATSAllow struct {
	Allow []string `json:"allow"`
}

// LoadUsers reads the declared users from dir.
func LoadUsers(dir string) ([]UserDecl, error) {
	files, err := jsonFiles(dir)
	if err != nil {
		return nil, err
	}
	users := make([]UserDecl, 0, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read user %s: %w", f, err)
		}
		var u UserDecl
		if err := json.Unmarshal(raw, &u); err != nil {
			return nil, fmt.Errorf("parse user %s: %w", f, err)
		}
		users = append(users, u)
	}
	sort.Slice(users, func(i, j int) bool { return users[i].User < users[j].User })
	return users, nil
}

// GenerateUsers builds the nats.conf accounts.APP.users array: the reconciler
// (generated from streams and consumers) first, then the declared users in
// sorted order. The second return value is the Secret keys the operator must
// seal into nats-users (one password per user).
func GenerateUsers(streams []nats.StreamConfig, consumers []ConsumerDecl, declared []UserDecl) ([]NATSUser, []string, error) {
	if err := ValidateUsers(declared, streams); err != nil {
		return nil, nil, err
	}
	users := []NATSUser{reconcilerUser(streams, consumers)}
	keys := []string{ReconcilerUser + "-password"}
	for _, d := range declared {
		users = append(users, NATSUser{
			User:     d.User,
			Password: "$NATS_" + strings.ToUpper(strings.ReplaceAll(d.User, "-", "_")) + "_PASSWORD",
			Permissions: NATSPermissions{
				Publish:   NATSAllow{Allow: d.Publish},
				Subscribe: NATSAllow{Allow: d.Subscribe},
			},
		})
		keys = append(keys, d.User+"-password")
	}
	return users, keys, nil
}

func reconcilerUser(streams []nats.StreamConfig, consumers []ConsumerDecl) NATSUser {
	allow := []string{"$JS.API.INFO"}
	for _, s := range streams {
		allow = append(allow,
			"$JS.API.STREAM.CREATE."+s.Name,
			"$JS.API.STREAM.UPDATE."+s.Name,
			"$JS.API.STREAM.INFO."+s.Name,
		)
	}
	for _, c := range consumers {
		allow = append(allow,
			"$JS.API.CONSUMER.CREATE."+c.Stream+"."+c.Durable,
			"$JS.API.CONSUMER.UPDATE."+c.Stream+"."+c.Durable,
			"$JS.API.CONSUMER.INFO."+c.Stream+"."+c.Durable,
		)
	}
	sort.Strings(allow)
	return NATSUser{
		User:     ReconcilerUser,
		Password: "$NATS_RECONCILER_PASSWORD",
		Permissions: NATSPermissions{
			Publish:   NATSAllow{Allow: allow},
			Subscribe: NATSAllow{Allow: []string{"_INBOX_" + ReconcilerUser + ".>"}},
		},
	}
}

// ValidateUsers checks the declared users against the stream set.
func ValidateUsers(users []UserDecl, streams []nats.StreamConfig) error {
	seen := make(map[string]bool, len(users))
	for _, u := range users {
		if u.User == "" {
			return fmt.Errorf("user with empty name")
		}
		if u.User == ReconcilerUser {
			return fmt.Errorf("user name %q is reserved for the reconciler", u.User)
		}
		if seen[u.User] {
			return fmt.Errorf("duplicate user %q", u.User)
		}
		seen[u.User] = true
		for _, p := range u.Publish {
			if strings.HasPrefix(p, "veridex.") && !subjectCoveredBy(p, streamSubjects(streams)) {
				return fmt.Errorf("user %q publish subject %q is not covered by any stream", u.User, p)
			}
		}
		for _, s := range u.Subscribe {
			prefix := "_INBOX_" + u.User
			if s != prefix+".>" && !strings.HasPrefix(s, prefix+".") {
				return fmt.Errorf("user %q subscribe subject %q must be its own inbox prefix", u.User, s)
			}
		}
	}
	return nil
}

func streamSubjects(streams []nats.StreamConfig) []string {
	var out []string
	for _, s := range streams {
		out = append(out, s.Subjects...)
	}
	return out
}
