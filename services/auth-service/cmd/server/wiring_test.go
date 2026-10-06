package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"sort"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/router"
)

// Every field of router.Dependencies must be set in main.go's literal. A
// field left out is a nil handler, and the router registers its method
// anyway: the route then panics on every request (2026-10-06, T1a drill:
// AdminTenantOffboard was never wired, so POST /v1/admin/tenants/{id}/offboard
// answered 500 since the code was migrated). Fields that are legitimately
// nil (an optional feature that is off) are still named in the literal, with
// a variable that may hold nil -- naming them is what this test checks.
func TestEveryRouterDependencyIsWired(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]bool
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		sel, ok := lit.Type.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Dependencies" {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "router" {
			return true
		}
		if keys != nil {
			t.Fatal("more than one router.Dependencies literal in main.go")
		}
		keys = map[string]bool{}
		for _, e := range lit.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok {
					keys[id.Name] = true
				}
			}
		}
		return false
	})
	if keys == nil {
		t.Fatal("no router.Dependencies literal found in main.go")
	}
	var missing []string
	typ := reflect.TypeOf(router.Dependencies{})
	for i := 0; i < typ.NumField(); i++ {
		if name := typ.Field(i).Name; !keys[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("router.Dependencies fields not set in main.go (each is a nil handler that panics on its route): %v", missing)
	}
}
