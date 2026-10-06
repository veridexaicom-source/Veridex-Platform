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
				Publish:   NATSAllow{Allow: expandPublish(d.Publish, streams)},
				Subscribe: NATSAllow{Allow: d.Subscribe},
			},
		})
		keys = append(keys, d.User+"-password")
	}
	return users, keys, nil
}

// expandPublish expands a "$JS.API.STREAM.MSG.GET.>" intent into one exact
// per-stream entry, so a user that needs to read originals by sequence is
// never granted an arbitrary-stream read ("...MSG.GET.>").
func expandPublish(publish []string, streams []nats.StreamConfig) []string {
	out := make([]string, 0, len(publish)+len(streams))
	for _, p := range publish {
		if p == "$JS.API.STREAM.MSG.GET.>" {
			for _, s := range streams {
				out = append(out, "$JS.API.STREAM.MSG.GET."+s.Name)
			}
			continue
		}
		out = append(out, p)
	}
	return out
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
		// nats.go sends consumer create/update to CONSUMER.CREATE.<stream>.<name>,
		// appending ".<filter_subject>" when a filter is set; there is no
		// CONSUMER.UPDATE endpoint.
		allow = append(allow,
			"$JS.API.CONSUMER.CREATE."+c.Stream+"."+c.Durable,
			"$JS.API.CONSUMER.CREATE."+c.Stream+"."+c.Durable+".>",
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

// ValidateUsers checks the declared users against the stream set and rejects
// any non-reconciler user holding stream/consumer management or advisory rights.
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
			switch {
			case strings.HasPrefix(p, "veridex."):
				if !subjectCoveredBy(p, streamSubjects(streams)) {
					return fmt.Errorf("user %q publish subject %q is not covered by any stream", u.User, p)
				}
			case strings.HasPrefix(p, "$JS."):
				if !allowedJSPublish(p) {
					return fmt.Errorf("user %q publish subject %q is not a permitted JetStream API subject", u.User, p)
				}
			default:
				return fmt.Errorf("user %q publish subject %q must be veridex.* or a permitted $JS.* subject", u.User, p)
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

// allowedJSPublish is the allow-list of JetStream API subjects a non-reconciler
// user may publish. Anything else ($JS.API.>, STREAM.CREATE/DELETE/PURGE,
// CONSUMER.CREATE/DELETE, $JS.EVENT.*, ...) is a management or advisory right
// that only the reconciler (or the server) may hold.
func allowedJSPublish(subject string) bool {
	for _, prefix := range []string{
		"$JS.API.INFO",
		"$JS.API.STREAM.MSG.GET.",
		"$JS.API.CONSUMER.INFO.",
		"$JS.API.CONSUMER.MSG.NEXT.",
		"$JS.ACK.",
	} {
		if strings.HasPrefix(subject, prefix) {
			return true
		}
	}
	return false
}

func streamSubjects(streams []nats.StreamConfig) []string {
	var out []string
	for _, s := range streams {
		out = append(out, s.Subjects...)
	}
	return out
}
