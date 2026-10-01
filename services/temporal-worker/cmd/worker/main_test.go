package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"testing"
)

type fakeWorker struct{ stops atomic.Int32 }

func (f *fakeWorker) Stop() { f.stops.Add(1) }

func TestServeExitPaths(t *testing.T) {
	boom, gone := errors.New("listen failed"), errors.New("namespace not found")
	for name, tc := range map[string]struct {
		cancel        bool
		srvErr, fatal error
		wantErr       error
		wantStops     int32
	}{
		"signal stops the worker":           {cancel: true, wantStops: 1},
		"server closed stops the worker":    {srvErr: http.ErrServerClosed, wantStops: 1},
		"server error stops and fails":      {srvErr: boom, wantErr: boom, wantStops: 1},
		"fatal fails without a second Stop": {fatal: gone, wantErr: gone},
		// With two events ready, select may take either first; both orders
		// must end the same way: the SDK is already stopping the worker, so
		// serve must not call Stop, and must report the fatal error.
		"fatal and signal together":       {cancel: true, fatal: gone, wantErr: gone},
		"fatal and server error together": {srvErr: boom, fatal: gone, wantErr: gone},
	} {
		t.Run(name, func(t *testing.T) {
			for range 50 { // repeat, so both select orders are exercised
				ctx, cancel := context.WithCancel(context.Background())
				srvErr, fatal := make(chan error, 1), make(chan error, 1)
				if tc.cancel {
					cancel()
				}
				if tc.srvErr != nil {
					srvErr <- tc.srvErr
				}
				if tc.fatal != nil {
					fatal <- tc.fatal
				}
				var ready atomic.Bool
				ready.Store(true)
				w := &fakeWorker{}

				err := serve(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), &ready, w, srvErr, fatal)
				cancel()

				if ready.Load() {
					t.Fatal("still ready after serve returned")
				}
				if tc.wantErr == nil && err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want it to wrap %v", err, tc.wantErr)
				}
				if got := w.stops.Load(); got != tc.wantStops {
					t.Fatalf("Stop called %d times, want %d", got, tc.wantStops)
				}
			}
		})
	}
}
