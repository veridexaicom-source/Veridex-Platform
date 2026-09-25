package model

import (
	"encoding/json"
	"reflect"
	"testing"
)

// PUT /v1/user/profile sits on the tenant self-service surface behind JWT +
// TenantGuard only. It used to decode UpdateUserRequest, so a body carrying
// pii_clearance reached the store and was written -- and token_service stamps
// pii_clearance into the JWT while forward_auth propagates it downstream as
// X-PII-Clearance. These tests pin the decode boundary that closes it.
func TestUpdateProfileRequest_IgnoresPrivilegedFields(t *testing.T) {
	// Exactly the escalation attempt: a user asking for clearance, a status
	// change, a department move, an email swap and roles, alongside the one
	// field they may legitimately set.
	body := []byte(`{
		"display_name": "Legitimate Rename",
		"pii_clearance": 99,
		"status": "active",
		"department_id": "11111111-1111-4111-8111-111111111111",
		"email": "attacker@evil.example",
		"roles": ["22222222-2222-4222-8222-222222222222"]
	}`)

	var req UpdateProfileRequest
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if req.DisplayName == nil || *req.DisplayName != "Legitimate Rename" {
		t.Errorf("display_name should still be accepted, got %v", req.DisplayName)
	}

	// The type is the guard: anything not declared on it cannot survive the
	// decode, so there is no field left for a later change to forget to nil.
	fields := map[string]bool{}
	rt := reflect.TypeOf(req)
	for i := 0; i < rt.NumField(); i++ {
		fields[rt.Field(i).Name] = true
	}
	for _, forbidden := range []string{"PIIClearance", "Status", "DepartmentID", "Email", "Roles"} {
		if fields[forbidden] {
			t.Errorf("UpdateProfileRequest must not carry %s — it is settable only on a privileged surface", forbidden)
		}
	}
}

// Guards the regression directly: if someone re-points the handler at
// UpdateUserRequest, that type still decodes pii_clearance, and this test
// documents why that must not be what /user/profile decodes into.
func TestUpdateUserRequest_StillCarriesPrivilegedFields(t *testing.T) {
	var admin UpdateUserRequest
	if err := json.Unmarshal([]byte(`{"pii_clearance": 99, "status": "active"}`), &admin); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if admin.PIIClearance == nil || *admin.PIIClearance != 99 {
		t.Fatal("UpdateUserRequest is expected to accept pii_clearance; if this changed, revisit whether the split is still needed")
	}
	if admin.Status == nil {
		t.Fatal("UpdateUserRequest is expected to accept status")
	}
	// The point: this shape is fine for the admin surface and must never be
	// what the self-service handler decodes.
}

func TestUpdateProfileRequest_CarriesPreferences(t *testing.T) {
	// D3G-29: per-user UI state persisted server-side so it follows the user
	// across devices, rather than living in component state or localStorage.
	body := []byte(`{"preferences":{"theme":"dark","viewMode":"grid","density":"compact","sort":"name:asc"}}`)

	var req UpdateProfileRequest
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if req.Preferences["theme"] != "dark" || req.Preferences["viewMode"] != "grid" {
		t.Errorf("preferences did not round-trip: %#v", req.Preferences)
	}
	if req.DisplayName != nil {
		t.Error("display_name absent from the body must stay nil, so a preferences-only update does not blank the name")
	}
}
