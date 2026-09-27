package store

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// fakeTx only has to be a pgx.Tx value in the context; its methods are never
// called by these tests.
type fakeTx struct{ pgx.Tx }

func TestDBReturnsPoolWithoutTransaction(t *testing.T) {
	pool := &pgxpool.Pool{}
	if got := db(context.Background(), pool); got != DBTX(pool) {
		t.Fatalf("db without a bound transaction = %v, want the pool", got)
	}
}

func TestDBReturnsBoundTransaction(t *testing.T) {
	tx := fakeTx{}
	ctx := context.WithValue(context.Background(), txKey{}, pgx.Tx(tx))
	if got := db(ctx, &pgxpool.Pool{}); got != DBTX(tx) {
		t.Fatalf("db with a bound transaction = %v, want the transaction", got)
	}
}

func TestInTenantRejectsNilTenant(t *testing.T) {
	called := false
	err := InTenant(context.Background(), &pgxpool.Pool{}, uuid.Nil, func(context.Context) error {
		called = true
		return nil
	})
	if err == nil || called {
		t.Fatalf("InTenant(uuid.Nil) = %v, fn called = %v; want an error and fn not called", err, called)
	}
}

func TestInTenantRejectsReentry(t *testing.T) {
	ctx := context.WithValue(context.Background(), txKey{}, pgx.Tx(fakeTx{}))
	called := false
	err := InTenant(ctx, &pgxpool.Pool{}, uuid.New(), func(context.Context) error {
		called = true
		return nil
	})
	if err == nil || called {
		t.Fatalf("nested InTenant = %v, fn called = %v; want an error and fn not called", err, called)
	}
}

func TestTenantSetting(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		want string
	}{
		{"no tenant", context.Background(), ""},
		{"tenant", WithTenant(context.Background(), id), id.String()},
		{"uuid.Nil", WithTenant(context.Background(), uuid.Nil), ""},
		{"innermost wins", WithTenant(WithTenant(context.Background(), uuid.New()), id), id.String()},
	} {
		if got := tenantSetting(tc.ctx); got != tc.want {
			t.Errorf("%s: tenantSetting = %q, want %q", tc.name, got, tc.want)
		}
	}
}
