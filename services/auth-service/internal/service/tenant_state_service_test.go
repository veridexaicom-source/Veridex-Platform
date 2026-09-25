package service

import "testing"

// TestTenantStateTransition_PureLogic exercises validTransitions -- the
// exact table TenantStateService.Transition consults -- directly. The
// grace-period boundary itself (EG146's live assertion) is proven end-to-end
// against real Postgres with the clock injected via nowFunc in
// phase13a_tenant_state_integration_test.go; this test covers the state
// machine's shape (which transitions exist at all) without needing a
// database.
func TestTenantStateTransition_PureLogic(t *testing.T) {
	cases := []struct {
		name    string
		from    string
		to      string
		wantErr bool
	}{
		{"active to suspended is allowed", "active", "suspended", false},
		{"suspended to active is allowed (un-suspend)", "suspended", "active", false},
		{"suspended to deprovisioned is allowed", "suspended", "deprovisioned", false},
		{"active to deprovisioned directly is rejected", "active", "deprovisioned", true},
		{"deprovisioned is terminal: no transitions out", "deprovisioned", "active", true},
		{"deprovisioned is terminal: no transitions out (suspended)", "deprovisioned", "suspended", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			allowed := contains(validTransitions[tc.from], tc.to)
			if tc.wantErr && allowed {
				t.Fatalf("expected %s -> %s to be rejected, but validTransitions allows it", tc.from, tc.to)
			}
			if !tc.wantErr && !allowed {
				t.Fatalf("expected %s -> %s to be allowed, but validTransitions rejects it", tc.from, tc.to)
			}
		})
	}
}
