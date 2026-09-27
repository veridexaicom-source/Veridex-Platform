package store

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// These stand in for the three shapes of code that can reach the checkout
// hook. recordUnscoped is called where the hook would be, so the stack above
// it is the one production sees (runtime.Callers skips recordUnscoped).

type unscopedProbe struct{}

//go:noinline
func (*unscopedProbe) Direct() { recordUnscoped() }

//go:noinline
func (*unscopedProbe) ViaHelper() { unscopedProbeHelper() }

// unscopedProbeHelper is a package-level helper called by a store method, like
// tenant_state_store.go's latestTx and insertTx.
//
//go:noinline
func unscopedProbeHelper() { recordUnscoped() }

// unscopedProbePing is a package-level function no store method calls, like
// HealthCheck (the readiness ping).
//
//go:noinline
func unscopedProbePing() { recordUnscoped() }

// unscopedCount reads auth_db_unscoped_checkouts_total{method} from the
// default registry, where promauto registered it.
func unscopedCount(t *testing.T, method string) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, mf := range families {
		if mf.GetName() != "auth_db_unscoped_checkouts_total" {
			continue
		}
		for _, m := range mf.GetMetric() {
			for _, l := range m.GetLabel() {
				if l.GetName() == "method" && l.GetValue() == method {
					return m.GetCounter().GetValue()
				}
			}
		}
	}
	return 0
}

func TestUnscopedCheckoutLabels(t *testing.T) {
	const (
		direct = "store.(*unscopedProbe).Direct"
		via    = "store.(*unscopedProbe).ViaHelper"
		helper = "store.unscopedProbeHelper"
	)
	cases := []struct {
		name string
		call func()
		want string
	}{
		{"store method", (&unscopedProbe{}).Direct, direct},
		{"package helper inside a store method is attributed to the method", (&unscopedProbe{}).ViaHelper, via},
		{"package-level function outside any store method is other", unscopedProbePing, "other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := map[string]float64{}
			for _, m := range []string{direct, via, helper, ping, "other"} {
				before[m] = unscopedCount(t, m)
			}
			tc.call()
			for m, b := range before {
				want := b
				if m == tc.want {
					want++
				}
				if got := unscopedCount(t, m); got != want {
					t.Errorf("auth_db_unscoped_checkouts_total{method=%q} = %v, want %v", m, got, want)
				}
			}
		})
	}
}

// A package-level function is never logged: "other" is not a call site to
// chase before phase 3b.
func TestUnscopedPingNotLogged(t *testing.T) {
	unscopedLogged.Delete(ping)
	unscopedProbePing()
	if _, logged := unscopedLogged.Load(ping); logged {
		t.Fatalf("%s was recorded as a logged call site", ping)
	}
}

const ping = "store.unscopedProbePing"
