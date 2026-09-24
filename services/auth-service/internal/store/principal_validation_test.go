package store

import "testing"

func TestClassifyUserPrincipal(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		deleted bool
		valid   bool
		reason  string
	}{
		{"active", "active", false, true, PrincipalReasonEligible},
		{"inactive", "inactive", false, false, PrincipalReasonDeactivated},
		{"suspended", "suspended", false, false, PrincipalReasonDeactivated},
		{"deleted active", "active", true, false, PrincipalReasonDeactivated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyUserPrincipal(tt.status, tt.deleted)
			if got.Valid != tt.valid || got.Reason != tt.reason {
				t.Fatalf("got %+v, want valid=%v reason=%q", got, tt.valid, tt.reason)
			}
		})
	}
}
