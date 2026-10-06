package outbox

import (
	"bytes"
	"embed"
	"fmt"
	"regexp"
	"text/template"
)

//go:embed migrations/*.tmpl
var migrationFS embed.FS

// Roles names a service's database roles. They are CNPG managed roles in the
// service's Cluster spec; the migration only grants and revokes.
type Roles struct {
	App      string // application role: inserts outbox rows
	Relay    string // <service>_outbox_relay: publishes, marks, retains
	Operator string // <service>_outbox_operator: NOLOGIN, park/unpark only
}

// roleName is a plain, unquoted PostgreSQL identifier. Anything else is
// refused rather than quoted, so a rendered migration never carries SQL from
// the caller.
var roleName = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

func (r Roles) validate() error {
	seen := map[string]bool{}
	for _, n := range []struct{ field, name string }{{"App", r.App}, {"Relay", r.Relay}, {"Operator", r.Operator}} {
		if !roleName.MatchString(n.name) {
			return fmt.Errorf("outbox: role %s %q is not a plain lower-case identifier", n.field, n.name)
		}
		if seen[n.name] {
			return fmt.Errorf("outbox: role %q used twice; app, relay and operator must be distinct", n.name)
		}
		seen[n.name] = true
	}
	return nil
}

// RenderMigration returns the up and down SQL for a service's roles. Output
// depends only on the roles, so the same input always renders the same
// migration (adopters commit the rendered files; they are never edited after
// release).
func RenderMigration(r Roles) (up, down string, err error) {
	if err := r.validate(); err != nil {
		return "", "", err
	}
	render := func(name string) (string, error) {
		t, err := template.ParseFS(migrationFS, "migrations/"+name)
		if err != nil {
			return "", err
		}
		var b bytes.Buffer
		if err := t.Execute(&b, r); err != nil {
			return "", err
		}
		return b.String(), nil
	}
	if up, err = render("outbox.up.sql.tmpl"); err != nil {
		return "", "", err
	}
	if down, err = render("outbox.down.sql.tmpl"); err != nil {
		return "", "", err
	}
	return up, down, nil
}
