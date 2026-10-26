package model

// The scopes this service issues in user and service tokens. The token
// mint uses these constants, and store.IsPlatformScopeName derives its list
// from them, so a scope added here is reserved as a role name too (plan
// AUTH-ROLE-1, R1 and R2).
const (
	// ScopeAdminAll is platform-admin authority: issued only from the
	// system tenant's is_system superadmin row, and the one scope AdminGuard
	// and TenantGuard admit.
	ScopeAdminAll = "admin:*"
	// ScopeUserAll is issued from a tenant's own role named "user".
	ScopeUserAll = "user:*"
	// ScopeServiceDocuments is every service token's default scope.
	ScopeServiceDocuments = "service:documents"
	// ScopeProcessingAuthorizationHalt is the one elevated service scope.
	ScopeProcessingAuthorizationHalt = "processing-authorization:halt"
)

// IssuedScopes lists every scope above.
var IssuedScopes = []string{ScopeAdminAll, ScopeUserAll, ScopeServiceDocuments, ScopeProcessingAuthorizationHalt}
