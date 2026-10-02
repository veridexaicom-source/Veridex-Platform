package heartbeat

import (
	"context"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestPublisherNeverMovesBackwards(t *testing.T) {
	reg := prometheus.NewRegistry()
	p, err := NewPublisher(reg)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Unix(1_800_000_000, 0)
	ctx := context.Background()
	for _, step := range []struct {
		at   time.Time
		want float64
	}{
		{base, 1_800_000_000},
		{base, 1_800_000_000},                                            // repeat
		{base.Add(time.Minute), 1_800_000_060},                           // next tick
		{base.Add(30 * time.Second), 1_800_000_060},                      // late retry of an older tick
		{base.Add(90 * time.Second), 1_800_000_090},                      // next
		{base.Add(90*time.Second + time.Millisecond), 1_800_000_090.001}, // sub-second kept
	} {
		if err := p.PublishHeartbeatMetric(ctx, Tick{At: step.at}); err != nil {
			t.Fatal(err)
		}
		if got := testutil.ToFloat64(p.gauge); got != step.want {
			t.Errorf("after %s gauge %f, want %f", step.at, got, step.want)
		}
	}
	// A second publisher on the same registry is refused, not silently split.
	if _, err := NewPublisher(reg); err == nil {
		t.Error("registered the gauge twice")
	}
}
