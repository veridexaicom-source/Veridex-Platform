package heartbeat

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"go.temporal.io/sdk/activity"
)

func activityOpts() activity.RegisterOptions {
	return activity.RegisterOptions{Name: ActivityRecordHeartbeat}
}

func TestRecorderIsIdempotentAndMonotonic(t *testing.T) {
	var buf bytes.Buffer
	r := NewRecorder(slog.New(slog.NewTextHandler(&buf, nil)))
	ctx := context.Background()
	steps := []struct {
		tick     Tick
		recorded bool
	}{
		{Tick{Chain: "a", Generation: 0, Seq: 0}, true},
		{Tick{Chain: "a", Generation: 0, Seq: 0}, false}, // repeat
		{Tick{Chain: "a", Generation: 0, Seq: 1}, true},
		{Tick{Chain: "a", Generation: 0, Seq: 0}, false}, // late repeat of an older tick
		{Tick{Chain: "a", Generation: 1, Seq: 2}, true},  // after Continue-As-New
		{Tick{Chain: "a", Generation: 0, Seq: 9}, false}, // older generation, even with a higher seq
		{Tick{Chain: "b", Generation: 0, Seq: 0}, true},  // a fresh chain after a failed one
	}
	for i, s := range steps {
		buf.Reset()
		if err := r.RecordHeartbeat(ctx, s.tick); err != nil {
			t.Fatal(err)
		}
		recorded := strings.Contains(buf.String(), "msg=heartbeat ")
		if recorded != s.recorded {
			t.Errorf("step %d %+v: recorded=%v, want %v (%s)", i, s.tick, recorded, s.recorded, buf.String())
		}
	}
	if last, _ := r.Last(); last.Chain != "b" || last.Seq != 0 {
		t.Errorf("last %+v", last)
	}
}
