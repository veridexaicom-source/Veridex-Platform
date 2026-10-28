package store

// AUTH-ROLE-1 protected gates AR-G1 and AR-G2, unit level (plan revision
// 3, R1 and R2; confirm review AR-Q11, AR-Q14/AR-C6, AR-Q10). Written by
// the independent gate-test implementer (lean operating guide Section
// 2A.4, ledger row O141), not by the builder.
//
// Mutations: drop NFKC, the default-ignorable removal or the case fold
// from NormalizeRoleName; drop the ':' rule or a prefix from
// IsPlatformScopeName; let checkNewRoleName accept a Cf character other
// than ZWNJ/ZWJ, or refuse ZWNJ/ZWJ; loosen either regex in
// ValidPermissionFields, or drop its platform-scope-name check.

import (
	"strings"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

func TestAuthRole1_NormalizeRoleName(t *testing.T) {
	for in, want := range map[string]string{
		"\uff41dmin":                     "admin",
		"\uff21\uff24\uff2d\uff29\uff2e": "admin",
		"tenant\u200d-admin":             "tenant-admin",
		"tenant\u200c-admin":             "tenant-admin",
		"super\u00adadmin":               "superadmin",
		"admin\u00a0":                    "admin",
		"\u3000Admin\u3000":              "admin",
		"Tenant-Admin\ufe0f":             "tenant-admin",
		" Department-Admin ":             "department-admin",
	} {
		if got := NormalizeRoleName(in); got != want {
			t.Errorf("NormalizeRoleName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAuthRole1_IsPlatformScopeName(t *testing.T) {
	for _, n := range []string{"admin", "Admin ", "ADMIN", "\uff41dmin", "admin:x", "admin:*", "service", "processing-authorization",
		"Processing-Authorization", "x:y", ":", "editor:read", "ad\u200dmin"} {
		if !IsPlatformScopeName(n) {
			t.Errorf("IsPlatformScopeName(%q) = false, want true", n)
		}
	}
	for _, n := range []string{"user", "users", "administrator", "admins", "editor", "service-desk", "superadmin", "tenant-admin"} {
		if IsPlatformScopeName(n) {
			t.Errorf("IsPlatformScopeName(%q) = true, want false", n)
		}
	}
	// The list follows the scopes the mint issues: every issued scope's
	// prefix except the intended per-tenant "user".
	for _, s := range model.IssuedScopes {
		prefix, _, _ := strings.Cut(s, ":")
		if got := IsPlatformScopeName(prefix); got != (prefix != "user") {
			t.Errorf("issued scope %q: IsPlatformScopeName(%q) = %v", s, prefix, got)
		}
	}
}

func TestAuthRole1_CheckNewRoleName(t *testing.T) {
	for _, n := range []string{"ed\u0007itor", "ed\nitor", "ed\titor", "ed\u007fitor", "ed\u200bitor", "ed\u2060itor",
		"editor\u202e", "ed\ufeffitor", "ed\u00aditor", "admin", "service:x"} {
		if checkNewRoleName(n) == nil {
			t.Errorf("checkNewRoleName(%q) accepted", n)
		}
	}
	for _, n := range []string{"editor", "\u00c9diteur", "na\u00efve", "\u0645\u062f\u06cc\u0631\u200c\u0641\u0631\u0648\u0634", "\u0915\u094d\u200d\u0937", "\u7ba1\u7406\u8005"} {
		if err := checkNewRoleName(n); err != nil {
			t.Errorf("checkNewRoleName(%q) = %v, want accepted", n, err)
		}
	}
}

func TestAuthRole1_ValidPermissionFields(t *testing.T) {
	for _, f := range [][2]string{
		{"documents", "read,admin:*"}, {"x,admin", "read"}, {"service", "documents"}, {"admin", "read"},
		{"processing-authorization", "halt"}, {"Docs", "read"}, {"docs ", "read"}, {"documents", "read write"},
		{"documents", "*"}, {"do*cs", "read"}, {"x:y", "read"}, {"\uff41dmin", "read"}, {"", "read"}, {"documents", ""},
		{"9docs", "read"}, {"-docs", "read"}, {"documents", ":read"}, {"documents", "-read"}, {"documents", "READ"},
	} {
		if ValidPermissionFields(f[0], f[1]) {
			t.Errorf("ValidPermissionFields(%q, %q) = true, want false", f[0], f[1])
		}
	}
	for _, f := range [][2]string{{"documents", "read"}, {"gate", "1:approve"}, {"ar_reports", "export-csv"}, {"users", "read"}, {"user", "read"}} {
		if !ValidPermissionFields(f[0], f[1]) {
			t.Errorf("ValidPermissionFields(%q, %q) = false, want true", f[0], f[1])
		}
	}
}
