package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func readiness(dbErr, redisErr error) *httptest.ResponseRecorder {
	h := NewHealthHandler(func() error { return dbErr }, func() error { return redisErr }, func() bool { return true })
	rec := httptest.NewRecorder()
	h.Readiness(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	return rec
}

func TestReadiness(t *testing.T) {
	down := errors.New("connection refused")

	if rec := readiness(nil, nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ready"`) {
		t.Fatalf("healthy: %d %s", rec.Code, rec.Body)
	}
	// A Redis outage must not take every replica out of service.
	if rec := readiness(nil, down); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"degraded"`) {
		t.Fatalf("redis down: %d %s, want 200 degraded", rec.Code, rec.Body)
	}
	for _, redisErr := range []error{nil, down} {
		if rec := readiness(down, redisErr); rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("database down (redis err %v): %d, want 503", redisErr, rec.Code)
		}
	}
}
