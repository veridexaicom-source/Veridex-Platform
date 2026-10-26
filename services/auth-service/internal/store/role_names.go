package store

import (
	"errors"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// Role and permission name rules (plan AUTH-ROLE-1, R1 and R2). Authority
// comes from role rows, never from names; these rules keep names from
// looking like authority to anything that reads them.

var roleNameFold = cases.Fold()

// NormalizeRoleName is the one comparison form for every role-name check:
// reserved names, platform scope names, the token issuance skip and the
// principal filter. It applies NFKC, removes default-ignorable code points
// (format characters such as ZWNJ and ZWJ, and variation selectors), folds
// case and trims Unicode white space, so a fullwidth "ａdmin" or a
// "tenant" + U+200D + "-admin" compares equal to the plain name (AUTH-ROLE-1
// plan review AR-Q11, AR-C4, AR-C6).
func NormalizeRoleName(name string) string {
	n := norm.NFKC.String(name)
	n = strings.Map(func(r rune) rune {
		if isDefaultIgnorable(r) {
			return -1
		}
		return r
	}, n)
	return strings.TrimSpace(roleNameFold.String(n))
}

func isDefaultIgnorable(r rune) bool {
	return unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || unicode.Is(unicode.Variation_Selector, r)
}

// platformScopeNames are the prefixes of every issued scope except the
// intended per-tenant "user" (model.IssuedScopes).
var platformScopeNames = func() map[string]bool {
	m := map[string]bool{}
	for _, s := range model.IssuedScopes {
		prefix, _, _ := strings.Cut(s, ":")
		if prefix != "user" {
			m[prefix] = true
		}
	}
	return m
}()

// IsPlatformScopeName reports whether a role name, normalized, is the
// prefix of an issued scope (admin, service, processing-authorization) or
// holds ':'. Such a name never yields a derived "<name>:read" scope and is
// never reported by the principal endpoint. It is kept apart from
// reservedRoleNames, so a legacy tenant row carrying one does not block the
// tenant's ingestion exchange (AUTH-ROLE-1, AR-Q2).
func IsPlatformScopeName(name string) bool {
	n := NormalizeRoleName(name)
	return platformScopeNames[n] || strings.Contains(n, ":")
}

// ErrInvalidRoleName refuses a new or changed role name that holds a control
// or format character, or that is a platform scope name.
var ErrInvalidRoleName = errors.New("role name is not allowed")

// checkNewRoleName applies R2's character and platform-scope rules to a name
// being created or changed. Reserved names are checked by the callers, which
// know the tenant.
func checkNewRoleName(name string) error {
	for _, r := range name {
		if unicode.Is(unicode.Cc, r) {
			return ErrInvalidRoleName
		}
		// ZWNJ and ZWJ are kept for Persian and Indic names; every other
		// format character is refused. NormalizeRoleName removes both
		// before any comparison.
		if unicode.Is(unicode.Cf, r) && r != '‌' && r != '‍' {
			return ErrInvalidRoleName
		}
	}
	if IsPlatformScopeName(name) {
		return ErrInvalidRoleName
	}
	return nil
}

var (
	permissionResourceType = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	permissionAction       = regexp.MustCompile(`^[a-z0-9][a-z0-9_:-]*$`)
)

// ErrInvalidPermission refuses a permission whose resource_type or action
// breaks the field rules.
var ErrInvalidPermission = errors.New("permission resource_type or action is not allowed")

// ValidPermissionFields reports whether a permission's fields follow R2: no
// ',', '*' or white space, and a resource_type that is not a platform scope
// name. ForwardAuth joins "<resource_type>:<action>" with commas into
// X-Roles, so these rules keep every element exactly one resource and one
// action, none starting with "admin:" or reproducing an issued scope
// (AUTH-ROLE-1, AR-C1, AR-Q10).
func ValidPermissionFields(resourceType, action string) bool {
	return permissionResourceType.MatchString(resourceType) &&
		permissionAction.MatchString(action) &&
		!IsPlatformScopeName(resourceType)
}
