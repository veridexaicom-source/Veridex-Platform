package store

import "testing"

func TestNormalizeRoleName(t *testing.T) {
	for in, want := range map[string]string{
		"department-admin":   "department-admin",
		" Department-Admin ": "department-admin",
		"SUPERADMIN":         "superadmin",
		"\tTenant-Admin\n":   "tenant-admin",
		"editor":             "editor",
	} {
		if got := NormalizeRoleName(in); got != want {
			t.Errorf("NormalizeRoleName(%q) = %q, want %q", in, got, want)
		}
	}
}
