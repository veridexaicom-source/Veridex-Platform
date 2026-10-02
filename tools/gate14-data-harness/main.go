// Command gate14-data-harness runs Gate 14 acceptance checks G14-C1 to
// G14-C4, end-state check G14-E5 and the Temporal database restore test
// G14-TR (temporal.go)
// (docs/evidence/gates/gate-14/acceptance-spec.md, fixed 2026-09-21
// on branch feat/gate-14-06-acceptance-spec) end to end from an operator
// machine, the same way tools/gate14-c5-harness runs G14-C5:
//
//  1. Target identity: the kube-system namespace UID must be the ledger's
//     cluster. Anything else is FAIL "wrong cluster" for every check, and
//     nothing is created.
//  2. Each check runs only if every authorization class it needs was
//     enabled with a flag (skill section 6); otherwise it is BLOCKED.
//  3. Client work runs as one-shot Jobs of tools/gate14-data-worker in the
//     namespace of the service it talks to, as that service's gate14 test
//     user, over verified TLS. Operator steps (pg_switch_wal, the B2
//     listing with the read-only restore key, the restore Cluster, the
//     Redis pod deletion, E5's NATS leader pod deletion) run here.
//  4. G14-E5 judges its prerequisites G14-C2, C4 and C5 from their
//     evidence files (-c2-evidence, -c4-evidence, -c5-evidence) before it
//     disrupts anything.
//  5. One evidence file per check: the skill section 5 header, every PASS
//     clause judged, and the unedited worker logs and SQL output.
//
// Exit status: 0 all PASS, 1 any FAIL or error, 2 otherwise BLOCKED.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The ledger's recorded cluster (docs/evidence/gate-ledger.md).
const ledgerKubeSystemUID = "d7d8a462-c503-49ed-a1e0-899f372f9465"

var imageRE = regexp.MustCompile(`^ghcr\.io/[a-z0-9-]+/gate14-data-worker@sha256:[0-9a-f]{64}$`)

type config struct {
	kubeconfig, context, image, outDir string
	temporalImage                      string
	repoCommit, planCommit, planSHA256 string
	capturedBy                         string
	checks                             []string
	allow                              map[string]bool
	keepRestore                        bool
	prereqEvidence                     map[string]string // "G14-C2" -> evidence file, for E5
}

type harness struct {
	k     *kube
	b2    lister
	image string
	nonce string
	now   func() time.Time
	sleep func(ctx context.Context, d time.Duration) error
	// Filled by C1 for C2's precondition "G14-C1 has passed in the same run".
	c1Passed       bool
	keepRestore    bool
	prereqEvidence map[string]string
	// The gate14-temporal-worker image, for G14-TR's marker workflows.
	temporalImage string
}

func realSleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// Authorization classes per check, from the acceptance spec.
var checkClasses = map[string][]string{
	"c1": {"test-write"},
	"c2": {"test-write", "create"},
	"c3": {"test-write"},
	"c4": {"test-write", "disrupt"},
	// The spec lists create and disrupt; the stream and its messages are
	// test data, so test-write is required as well.
	"e5": {"test-write", "create", "disrupt"},
	// Marker workflows are test data; the restore Cluster is created.
	"tr": {"test-write", "create"},
	// pg_switch_wal and one empty transaction on auth are test-write (no
	// row is written); the restore Cluster is created.
	"ar": {"test-write", "create"},
	// O10 bound checks, classes as the acceptance spec gives them. B6 and
	// B7 are "read": they write nothing (B7's worker Job only lists).
	"b3": {"test-write"},
	"b4": {"test-write"},
	"b5": {"test-write"},
	"b6": {},
	"b7": {},
}

var checkTitles = map[string]string{
	"c1": "WAL reaches external backup",
	"c2": "database restore",
	"c3": "NATS redelivery",
	"c4": "Redis loss causes no durable loss",
	"e5": "recovery tests",
	"tr": "Temporal database restore",
	"ar": "auth database restore",
	"b3": "PostgreSQL: plaintext, wrong password refused; verified TLS 1.3 works",
	"b4": "NATS: no credentials, plaintext, wrong password refused; TLS publish and HTTPS monitoring work",
	"b5": "Redis: plaintext, no auth, default user and TLS 1.2 refused; gate14 over TLS 1.3 works",
	"b6": "Git-sourced Secrets carry the test-only-O10 credential class",
	"b7": "test data only",
}

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	cfg, err := parseFlags(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate14-data-harness:", err)
		return 1
	}
	k, err := newKube(cfg.kubeconfig, cfg.context)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate14-data-harness:", err)
		return 1
	}
	nonce, err := newNonce(time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate14-data-harness:", err)
		return 1
	}
	h := &harness{k: k, image: cfg.image, temporalImage: cfg.temporalImage, nonce: nonce, now: time.Now, sleep: realSleep, keepRestore: cfg.keepRestore, prereqEvidence: cfg.prereqEvidence}
	if needsB2(cfg.checks) {
		if l, err := newB2Lister(); err == nil {
			h.b2 = l
		} else {
			fmt.Fprintln(os.Stderr, "gate14-data-harness:", err)
		}
	}

	// An interrupt cancels the checks but still lets them clean up and
	// write their evidence: a half-run mutation must not go unrecorded.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	reports := h.runAll(ctx, cfg.checks, cfg.allow)
	worst := 0
	for _, r := range reports {
		code := exitCode(r.Result())
		fmt.Printf("%s %s (nonce %s)%s\n", r.Check, r.Result(), nonce, reasonSuffix(r))
		path := filepath.Join(cfg.outDir, strings.ToLower(r.Check)+"-"+strings.ToLower(nonce)+".txt")
		if err := os.WriteFile(path, []byte(evidenceFile(cfg, r, nonce, code, time.Now())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "gate14-data-harness: write evidence:", err)
			return 1
		}
		fmt.Println("evidence:", path)
		worst = worse(worst, code)
	}
	return worst
}

func reasonSuffix(r *report) string {
	if s := r.Reason(); s != "" {
		return ": " + s
	}
	return ""
}

// worse orders exit codes FAIL(1) > BLOCKED(2) > PASS(0).
func worse(a, b int) int {
	rank := map[int]int{0: 0, 2: 1, 1: 2}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func needsB2(checks []string) bool {
	for _, c := range checks {
		if c == "c1" || c == "c2" || c == "tr" || c == "ar" {
			return true
		}
	}
	return false
}

// runAll checks identity once, then runs each requested check in order.
// C2 needs C1 in the same run, so asking for C2 runs C1 first.
func (h *harness) runAll(ctx context.Context, checks []string, allow map[string]bool) []*report {
	want := map[string]bool{}
	for _, c := range checks {
		want[c] = true
	}
	if want["c2"] {
		want["c1"] = true
	}
	var order []string
	for _, c := range []string{"c1", "c2", "c3", "c4", "e5", "tr", "ar", "b3", "b4", "b5", "b6", "b7"} {
		if want[c] {
			order = append(order, c)
		}
	}

	identity, uid, idErr := h.identity(ctx)
	var reports []*report
	for _, c := range order {
		r := newReport(checkID(c), checkTitles[c], checkClasses[c], h.now)
		r.Identity = identity
		reports = append(reports, r)
		switch {
		case idErr != nil:
			r.block("cannot read target identity: %v", idErr)
			continue
		case uid != ledgerKubeSystemUID:
			r.fail("wrong cluster: kube-system UID is not the ledger's %s", ledgerKubeSystemUID)
			continue
		}
		var missing []string
		for _, cl := range checkClasses[c] {
			if !allow[cl] {
				missing = append(missing, cl)
			}
		}
		if len(missing) > 0 {
			r.block("authorization class(es) %s not enabled (-allow-%s)", strings.Join(missing, ", "), strings.Join(missing, ", -allow-"))
			continue
		}
		r.logf("authorization classes enabled by the operator for this run: %s", strings.Join(checkClasses[c], ", "))
		switch c {
		case "c1":
			h.runC1(ctx, r)
			h.c1Passed = r.Result() == "PASS"
		case "c2":
			h.runC2(ctx, r)
		case "c3":
			h.runC3(ctx, r)
		case "c4":
			h.runC4(ctx, r)
		case "e5":
			h.runE5(ctx, r)
		case "tr":
			h.runTR(ctx, r)
		case "ar":
			h.runAR(ctx, r)
		case "b3":
			h.runB3(ctx, r)
		case "b4":
			h.runB4(ctx, r)
		case "b5":
			h.runB5(ctx, r)
		case "b6":
			h.runB6(ctx, r)
		case "b7":
			h.runB7(ctx, r)
		}
	}
	return reports
}

func checkID(c string) string { return "G14-" + strings.ToUpper(c) }

// identity returns the description written to the evidence and, separately,
// the kube-system UID itself. The wrong-cluster gate compares the UID value
// exactly, never the description: the API host text is not part of the
// identity (Tier 2 review 2026-09-26, second pass, finding 2).
func (h *harness) identity(ctx context.Context) (string, string, error) {
	ns, err := h.k.cs.CoreV1().Namespaces().Get(ctx, "kube-system", metav1.GetOptions{})
	if err != nil {
		return "", "", err
	}
	return fmt.Sprintf("kube-system namespace UID %s; API %s", ns.UID, h.k.host), string(ns.UID), nil
}

var identityUIDRE = regexp.MustCompile(`^kube-system namespace UID ([0-9a-f-]{36})(;|$)`)

// evidenceUID is the kube-system UID a harness evidence header records as
// its target, or "" when the header is not in that exact form.
func evidenceUID(targetIdentity string) string {
	if m := identityUIDRE.FindStringSubmatch(strings.TrimSpace(targetIdentity)); m != nil {
		return m[1]
	}
	return ""
}

func parseFlags(args []string) (config, error) {
	cfg := config{allow: map[string]bool{}, prereqEvidence: map[string]string{}}
	var c2ev, c4ev, c5ev string
	var checks string
	var tw, cr, ds bool
	fs := flag.NewFlagSet("gate14-data-harness", flag.ContinueOnError)
	fs.StringVar(&cfg.kubeconfig, "kubeconfig", "", "kubeconfig able to create Jobs/Clusters, exec and delete pods (required; the default read-only one cannot run this)")
	fs.StringVar(&cfg.context, "context", "", "kubeconfig context (default: current-context)")
	fs.StringVar(&cfg.image, "image", "", "worker image by digest, ghcr.io/…/gate14-data-worker@sha256:… (required unless -checks is only tr, ar and/or b6)")
	fs.StringVar(&cfg.temporalImage, "temporal-image", "", "Temporal worker image by digest, ghcr.io/…/gate14-temporal-worker@sha256:… (required for tr)")
	fs.StringVar(&cfg.outDir, "out", "", "directory for the evidence files (required)")
	fs.StringVar(&cfg.repoCommit, "repo-commit", "", "commit the tested state was built from (required)")
	fs.StringVar(&cfg.planCommit, "plan-commit", "", "plan commit, recorded in the evidence")
	fs.StringVar(&cfg.planSHA256, "plan-sha256", "", "plan sha256, recorded in the evidence")
	fs.StringVar(&cfg.capturedBy, "captured-by", "agent", "agent or operator-captured")
	fs.StringVar(&checks, "checks", "", "comma-separated subset of c1,c2,c3,c4,e5,tr,ar,b3,b4,b5,b6,b7 (required)")
	fs.BoolVar(&tw, "allow-test-write", false, "the owner authorized THIS run to write test data (markers, pg_switch_wal, stream, keys)")
	fs.BoolVar(&cr, "allow-create", false, "the owner authorized THIS run to create (and afterwards delete) a restore Cluster, its ObjectStore, Secret, PVCs, PVs and Longhorn volumes (c2, tr, ar)")
	fs.BoolVar(&ds, "allow-disrupt", false, "the owner authorized THIS run to delete the Redis pod (c4) and the NATS stream leader's pod (e5)")
	fs.StringVar(&c2ev, "c2-evidence", "", "G14-C2 evidence file (required for e5)")
	fs.StringVar(&c4ev, "c4-evidence", "", "G14-C4 evidence file (required for e5)")
	fs.StringVar(&c5ev, "c5-evidence", "", "G14-C5 evidence file (required for e5)")
	fs.BoolVar(&cfg.keepRestore, "keep-restore", false, "leave the restore Cluster (c2, tr, ar) in place for inspection (then delete it by hand)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	var missing []string
	for name, v := range map[string]string{"-kubeconfig": cfg.kubeconfig, "-out": cfg.outDir, "-repo-commit": cfg.repoCommit, "-checks": checks} {
		if v == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return cfg, fmt.Errorf("required: %s", strings.Join(missing, ", "))
	}
	if cfg.capturedBy != "agent" && cfg.capturedBy != "operator-captured" {
		return cfg, errors.New("-captured-by must be agent or operator-captured")
	}
	seen := map[string]bool{}
	for _, c := range strings.Split(checks, ",") {
		c = strings.ToLower(strings.TrimSpace(c))
		if _, ok := checkClasses[c]; !ok {
			return cfg, fmt.Errorf("-checks: unknown check %q", c)
		}
		if !seen[c] {
			cfg.checks = append(cfg.checks, c)
			seen[c] = true
		}
	}
	// tr uses its own worker image; ar and b6 run no worker at all.
	needsImage := false
	for _, c := range cfg.checks {
		if c != "tr" && c != "ar" && c != "b6" {
			needsImage = true
		}
	}
	if cfg.image == "" && needsImage {
		return cfg, errors.New("required: -image")
	}
	if cfg.image != "" && !imageRE.MatchString(cfg.image) {
		return cfg, errors.New("-image must be ghcr.io/<owner>/gate14-data-worker@sha256:<64 hex>; a tag is not accepted")
	}
	if seen["tr"] && cfg.temporalImage == "" {
		return cfg, errors.New("tr requires: -temporal-image")
	}
	if cfg.temporalImage != "" && !temporalImageRE.MatchString(cfg.temporalImage) {
		return cfg, errors.New("-temporal-image must be ghcr.io/<owner>/gate14-temporal-worker@sha256:<64 hex>; a tag is not accepted")
	}
	if seen["e5"] {
		var miss []string
		for name, v := range map[string]string{"-c2-evidence": c2ev, "-c4-evidence": c4ev, "-c5-evidence": c5ev} {
			if v == "" {
				miss = append(miss, name)
			}
		}
		if len(miss) > 0 {
			sort.Strings(miss)
			return cfg, fmt.Errorf("e5 requires: %s", strings.Join(miss, ", "))
		}
		cfg.prereqEvidence = map[string]string{"G14-C2": c2ev, "G14-C4": c4ev, "G14-C5": c5ev}
	}
	cfg.allow["test-write"], cfg.allow["create"], cfg.allow["disrupt"] = tw, cr, ds
	return cfg, nil
}

func newNonce(now time.Time) (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return now.UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b), nil
}

// evidenceFile renders the skill section 5 header, the judged clauses and
// the unedited output. The kubeconfig is named by file name only.
func evidenceFile(cfg config, r *report, nonce string, exit int, now time.Time) string {
	lim := "none identified"
	if len(r.Limitations) > 0 {
		lim = strings.Join(r.Limitations, "; ")
	}
	cmd := fmt.Sprintf("gate14-data-harness -kubeconfig <%s>", filepath.Base(cfg.kubeconfig))
	if cfg.image != "" {
		cmd += " -image " + cfg.image
	}
	if cfg.temporalImage != "" {
		cmd += " -temporal-image " + cfg.temporalImage
	}
	cmd += fmt.Sprintf(" -checks %s -out %s -repo-commit %s", strings.Join(cfg.checks, ","), cfg.outDir, cfg.repoCommit)
	for _, cl := range []string{"test-write", "create", "disrupt"} {
		if cfg.allow[cl] {
			cmd += " -allow-" + cl
		}
	}
	if cfg.keepRestore {
		cmd += " -keep-restore"
	}
	for _, c := range e5Prereqs {
		if p := cfg.prereqEvidence[c]; p != "" {
			cmd += fmt.Sprintf(" -%s-evidence %s", strings.ToLower(strings.TrimPrefix(c, "G14-")), p)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "gate: 14\n")
	fmt.Fprintf(&b, "check: %s\n", r.Check)
	fmt.Fprintf(&b, "captured_utc: %s\n", now.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "repo_commit: %s\n", orUnknown(cfg.repoCommit))
	fmt.Fprintf(&b, "plan_commit: %s\n", orUnknown(cfg.planCommit))
	fmt.Fprintf(&b, "plan_sha256: %s\n", orUnknown(cfg.planSHA256))
	fmt.Fprintf(&b, "target_identity: %s\n", orUnknown(r.Identity))
	fmt.Fprintf(&b, "captured_by: %s\n", cfg.capturedBy)
	fmt.Fprintf(&b, "command: %s\n", cmd)
	fmt.Fprintf(&b, "exit_status: %d\n", exit)
	fmt.Fprintf(&b, "proof_class: live\n")
	fmt.Fprintf(&b, "result: %s\n", r.Result())
	fmt.Fprintf(&b, "limitations: %s\n", lim)
	fmt.Fprintf(&b, "run_nonce: %s\n", nonce)
	fmt.Fprintf(&b, "authorization_classes: %s\n", strings.Join(r.Class, ", "))
	fmt.Fprintf(&b, "\n%s\n", r.Title)
	if s := r.Reason(); s != "" {
		fmt.Fprintf(&b, "reason: %s\n", s)
	}
	fmt.Fprintf(&b, "\n--- PASS clauses ---\n")
	for _, a := range r.Assertions {
		v := "PASS"
		if !a.Pass {
			v = "FAIL"
		}
		fmt.Fprintf(&b, "%s  %s  (%s)\n", v, a.Name, a.Detail)
	}
	fmt.Fprintf(&b, "\n--- harness ---\n")
	for _, l := range r.Log {
		fmt.Fprintln(&b, l)
	}
	for _, raw := range r.Raw {
		fmt.Fprintf(&b, "\n%s\n", raw)
	}
	return b.String()
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "UNKNOWN"
	}
	return s
}
