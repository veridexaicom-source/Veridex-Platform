package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// evidence writes a prerequisite evidence file with the given header.
func evidence(t *testing.T, check, result, uid string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), strings.ToLower(check)+".txt")
	// The body repeats "result: PASS": only the header may count.
	body := fmt.Sprintf("gate: 14\ncheck: %s\ncaptured_utc: 2026-09-24T13:04:42Z\nrepo_commit: abc\n"+
		"target_identity: kube-system namespace UID %s; API https://127.0.0.1:16443\nproof_class: live\nresult: %s\nrun_nonce: n\n\nresult: PASS\n", check, uid, result)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func e5Harness(t *testing.T, w *world) *harness {
	h := w.build()
	h.prereqEvidence = map[string]string{}
	for _, c := range e5Prereqs {
		h.prereqEvidence[c] = evidence(t, c, "PASS", ledgerKubeSystemUID)
	}
	return h
}

func runE5Check(t *testing.T, h *harness, allowed map[string]bool) *report {
	t.Helper()
	rs := h.runAll(context.Background(), []string{"e5"}, allowed)
	if len(rs) != 1 || rs[0].Check != "G14-E5" {
		t.Fatalf("reports = %v", rs)
	}
	return rs[0]
}

func TestE5HappyPath(t *testing.T) {
	w := newWorld(t)
	h := e5Harness(t, w)
	r := runE5Check(t, h, allClasses)
	if r.Result() != "PASS" {
		t.Fatalf("E5 = %s: %s\n%s", r.Result(), r.Reason(), strings.Join(r.Log, "\n"))
	}
	if len(r.Assertions) != 3+4 {
		t.Fatalf("want 3 prerequisite + 4 NATS clauses, got %d", len(r.Assertions))
	}
	if len(w.natsDeleted) != 1 || w.natsDeleted[0] != "nats-1" {
		t.Fatalf("deleted %v, want exactly nats-1", w.natsDeleted)
	}
	o := w.natsDeleteOpts[0]
	if o.GracePeriodSeconds == nil || *o.GracePeriodSeconds != 0 || o.Preconditions == nil || o.Preconditions.UID == nil || *o.Preconditions.UID != "u-nats-1" {
		t.Fatalf("delete options = %+v; want grace 0 and a UID precondition", o)
	}
	if !strings.Contains(strings.Join(r.Limitations, ";"), "upper bounds") {
		t.Errorf("the timing reference must be disclosed: %v", r.Limitations)
	}
}

// A replayed log (the follow stream reopened) must not delete twice.
func TestE5DeletesOnce(t *testing.T) {
	w := newWorld(t)
	w.e5Lines = []string{"G14E5LEADER nats-1", "G14E5LEADER nats-1", "G14E5LEADER nats-2"}
	r := runE5Check(t, e5Harness(t, w), allClasses)
	if len(w.natsDeleted) != 1 || r.Result() != "PASS" {
		t.Fatalf("deleted %v, result %s", w.natsDeleted, r.Result())
	}
}

// Prerequisites are judged before anything is created or deleted.
func TestE5PrerequisitesGateTheDisruption(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate func(t *testing.T, h *harness)
		want   string
	}{
		"C4 failed": {func(t *testing.T, h *harness) {
			h.prereqEvidence["G14-C4"] = evidence(t, "G14-C4", "FAIL", ledgerKubeSystemUID)
		}, "FAIL"},
		"C2 blocked": {func(t *testing.T, h *harness) {
			h.prereqEvidence["G14-C2"] = evidence(t, "G14-C2", "BLOCKED", ledgerKubeSystemUID)
		}, "FAIL"},
		"other cluster": {func(t *testing.T, h *harness) {
			h.prereqEvidence["G14-C5"] = evidence(t, "G14-C5", "PASS", "other-uid")
		}, "FAIL"},
		"wrong check": {func(t *testing.T, h *harness) {
			h.prereqEvidence["G14-C5"] = evidence(t, "G14-C3", "PASS", ledgerKubeSystemUID)
		}, "FAIL"},
		"missing file": {func(t *testing.T, h *harness) {
			h.prereqEvidence["G14-C2"] = filepath.Join(t.TempDir(), "absent.txt")
		}, "BLOCKED"},
		"no file given": {func(t *testing.T, h *harness) { delete(h.prereqEvidence, "G14-C5") }, "BLOCKED"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			h := e5Harness(t, w)
			tc.mutate(t, h)
			r := runE5Check(t, h, allClasses)
			if r.Result() != tc.want {
				t.Fatalf("E5 = %s (%s), want %s", r.Result(), r.Reason(), tc.want)
			}
			if len(w.jobsCreated) != 0 || len(w.natsDeleted) != 0 {
				t.Fatalf("created %v, deleted %v before prerequisites passed", w.jobsCreated, w.natsDeleted)
			}
		})
	}
}

func TestE5RefusesUnsafeDeletion(t *testing.T) {
	for name, mutate := range map[string]func(w *world){
		"another peer not ready": func(w *world) { w.natsNotReady = "nats-2" },
		"named pod not ready":    func(w *world) { w.natsNotReady = "nats-1" },
		"not a NATS pod":         func(w *world) { w.e5Lines = []string{"G14E5LEADER redis-cache-a"} },
		"unknown peer":           func(w *world) { w.e5Lines = []string{"G14E5LEADER nats-7"} },
		"path in name":           func(w *world) { w.e5Lines = []string{"G14E5LEADER nats-1/../x"} },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			mutate(w)
			r := runE5Check(t, e5Harness(t, w), allClasses)
			if len(w.natsDeleted) != 0 {
				t.Fatalf("deleted %v", w.natsDeleted)
			}
			if r.Result() == "PASS" {
				t.Fatal("E5 passed without a deletion")
			}
		})
	}
}

func TestE5Failures(t *testing.T) {
	for name, mutate := range map[string]func(w *world){
		"worker clause failed":         func(w *world) { w.e5Pass = false },
		"measured a different leader":  func(w *world) { w.e5OldLeader = "nats-2" },
		"nothing acked after failover": func(w *world) { w.e5AckedAfter = 0 },
		"TLS not verified":             func(w *world) { w.e5TLS = false },
		"never named a leader":         func(w *world) { w.e5Lines = []string{"startup noise"} },
		"pod not recreated":            func(w *world) { w.natsNoReplace = true },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			mutate(w)
			if r := runE5Check(t, e5Harness(t, w), allClasses); r.Result() != "FAIL" {
				t.Fatalf("E5 = %s (%s), want FAIL", r.Result(), r.Reason())
			}
		})
	}
}

func TestE5NeedsEveryClass(t *testing.T) {
	for _, missing := range []string{"test-write", "create", "disrupt"} {
		w := newWorld(t)
		allowed := allow("test-write", "create", "disrupt")
		delete(allowed, missing)
		r := runE5Check(t, e5Harness(t, w), allowed)
		if r.Result() != "BLOCKED" || len(w.jobsCreated) != 0 || len(w.natsDeleted) != 0 {
			t.Fatalf("without %s: %s, jobs %v, deleted %v", missing, r.Result(), w.jobsCreated, w.natsDeleted)
		}
	}
}

func TestE5WrongClusterDeletesNothing(t *testing.T) {
	w := newWorld(t)
	w.uid = "someone-else"
	r := runE5Check(t, e5Harness(t, w), allClasses)
	if r.Result() != "FAIL" || len(w.jobsCreated) != 0 || len(w.natsDeleted) != 0 {
		t.Fatalf("%s, jobs %v, deleted %v", r.Result(), w.jobsCreated, w.natsDeleted)
	}
}

func TestParseFlagsE5NeedsEvidence(t *testing.T) {
	base := []string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-image", testImage, "-checks", "e5"}
	if _, err := parseFlags(base); err == nil || !strings.Contains(err.Error(), "-c2-evidence") {
		t.Fatalf("e5 without evidence files: %v", err)
	}
	cfg, err := parseFlags(append(base, "-c2-evidence", "a", "-c4-evidence", "b", "-c5-evidence", "c"))
	if err != nil || cfg.prereqEvidence["G14-C4"] != "b" {
		t.Fatalf("%v %v", cfg.prereqEvidence, err)
	}
}
