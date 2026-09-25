// Not integration-tagged: reads source files, needs no database.
//
// Phase 16.5 D304: the structural guard against a fifth termination path
// bypassing MembershipLifecycleService. Scoped honestly -- this is a
// source-text check over the four known call sites, not a general-purpose
// static analyzer over the whole module. It answers the question that
// actually matters here: "do the four known termination call sites route
// through the lifecycle service, or does one of them still touch
// UserStore.Update{Status:...}/SoftDelete directly?" It does not claim to
// catch an entirely new, unknown fifth call site anywhere in the codebase --
// see the doc comment on checkNoRawTermination for the scope this
// deliberately does not cover.
package service_test

import (
	"os"
	"strings"
	"testing"
)

// termCallSite names one of the four places D304's design record identifies
// as capable of terminating a user, and what its function body must and must
// not contain.
type termCallSite struct {
	file        string
	funcName    string
	mustContain string // the lifecycle-service call this body must make
	mustNotHave string // the raw store call this body must NOT make directly
}

var terminationCallSites = []termCallSite{
	{
		file:        "../handler/tenant_admin.go",
		funcName:    "func (h *TenantAdminHandler) DeactivateUser(",
		mustContain: "h.lifecycle.Deactivate(",
		mustNotHave: "UpdateUserRequest{Status:",
	},
	{
		file:        "../handler/admin_user.go",
		funcName:    "func (h *AdminUserHandler) Delete(",
		mustContain: "h.lifecycle.SoftDelete(",
		mustNotHave: ".SoftDelete(ctx, userID)", // the raw UserStore.SoftDelete shape this handler used before Phase 16.5
	},
	{
		file:        "scim_service.go",
		funcName:    "func (s *SCIMService) DeactivateUser(",
		mustContain: "s.lifecycle.Deactivate(",
		mustNotHave: "UpdateUserRequest{Status:",
	},
	// SetUserActive is deliberately NOT in this list as a whole-function
	// check: it has a legitimate direct Status write on its active=true
	// (reactivation) branch, which is not a termination path. See
	// TestNoTerminationBypass_SetUserActiveDeactivateBranchUsesLifecycle
	// below for the narrower, branch-scoped assertion that IS correct for it.
}

// funcBody extracts the source text of one top-level function, from its
// signature line to its matching closing brace, by counting braces. Adequate
// for this repo's actual code (no brace-counting edge case like a `}` inside
// a string literal appears in any of the four bodies under test -- verified
// by inspection, not assumed), and simpler and more transparent than pulling
// in go/ast for a four-function check.
func funcBody(t *testing.T, path, signature string) string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	s := string(src)
	start := strings.Index(s, signature)
	if start < 0 {
		t.Fatalf("%s: function signature %q not found -- has it been renamed or removed?", path, signature)
	}
	openBrace := strings.Index(s[start:], "{")
	if openBrace < 0 {
		t.Fatalf("%s: no opening brace found after %q", path, signature)
	}
	depth := 0
	for i := start + openBrace; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	t.Fatalf("%s: unbalanced braces scanning %q -- funcBody's brace counter cannot parse this function", path, signature)
	return ""
}

// TestNoTerminationBypass is the structural guard itself: every known
// termination call site must call into the lifecycle service and must not
// construct the raw request shape it replaced.
func TestNoTerminationBypass(t *testing.T) {
	for _, cs := range terminationCallSites {
		t.Run(cs.funcName, func(t *testing.T) {
			body := funcBody(t, cs.file, cs.funcName)
			if !strings.Contains(body, cs.mustContain) {
				t.Fatalf("%s does not call %q -- this termination path may be bypassing MembershipLifecycleService", cs.funcName, cs.mustContain)
			}
			if strings.Contains(body, cs.mustNotHave) {
				t.Fatalf("%s still contains %q -- a raw store call alongside (or instead of) the lifecycle service call", cs.funcName, cs.mustNotHave)
			}
		})
	}
}

// TestNoTerminationBypass_SetUserActiveDeactivateBranchUsesLifecycle checks
// SetUserActive's active=false branch specifically, rather than the whole
// function -- the active=true (reactivation) branch legitimately sets Status
// directly and is out of scope for this guard by design (reactivating a user
// must not itself revoke anything).
func TestNoTerminationBypass_SetUserActiveDeactivateBranchUsesLifecycle(t *testing.T) {
	body := funcBody(t, "scim_service.go", "func (s *SCIMService) SetUserActive(")
	branchStart := strings.Index(body, "if !active {")
	if branchStart < 0 {
		t.Fatal("SetUserActive no longer has an `if !active {` branch -- has the deactivation path been restructured? This guard needs updating, not silently passing.")
	}
	// The reactivation branch's own direct Status write (status := "active" ...
	// Update) is legitimate and lives AFTER this branch's closing brace in the
	// current implementation; scoping the window to end at the branch's own
	// closing brace keeps this check from false-failing on that later,
	// deliberately-direct write.
	branchDepth := 0
	branchEnd := -1
	for i := branchStart; i < len(body); i++ {
		switch body[i] {
		case '{':
			branchDepth++
		case '}':
			branchDepth--
			if branchDepth == 0 {
				branchEnd = i + 1
			}
		}
		if branchEnd != -1 {
			break
		}
	}
	if branchEnd == -1 {
		t.Fatal("could not find the end of the `if !active {` branch -- unbalanced braces")
	}
	branch := body[branchStart:branchEnd]
	if !strings.Contains(branch, "s.lifecycle.Deactivate(") {
		t.Fatal("SetUserActive's active=false branch does not call s.lifecycle.Deactivate -- SCIM PATCH active=false may be bypassing MembershipLifecycleService")
	}
	if strings.Contains(branch, "UpdateUserRequest{Status:") {
		t.Fatal("SetUserActive's active=false branch still constructs UpdateUserRequest{Status:...} directly")
	}
}
