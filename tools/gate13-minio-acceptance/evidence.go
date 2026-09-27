package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// result is one check's outcome. Output holds the unedited observations the
// evidence file reproduces below its header.
type result struct {
	ID          string
	Result      string // PASS | FAIL | BLOCKED
	Command     string
	ExitStatus  int
	Limitations string
	Output      []string
	Duration    time.Duration
}

func (r *result) logf(format string, args ...any) {
	r.Output = append(r.Output, fmt.Sprintf(format, args...))
}

func (r *result) fail(format string, args ...any) result {
	r.Result = "FAIL"
	r.logf("FAIL: "+format, args...)
	return *r
}

func (r *result) pass() result {
	r.Result = "PASS"
	return *r
}

// check is one clause of the plan's acceptance evidence.
type check struct {
	id          string
	title       string
	destructive bool
	fn          func(context.Context, *runner) result
}

// writeEvidence writes the YAML header the skill's section 5 requires,
// followed by the unedited output. proof_class is always "live": this harness
// only ever runs against a real server set, and a check that could not reach
// one reports BLOCKED rather than inventing an isolated proof.
func writeEvidence(path string, cfg config, c check, res result) error {
	var b strings.Builder
	fmt.Fprintf(&b, "gate: %s\n", gateOf(res.ID))
	fmt.Fprintf(&b, "check: %s\n", res.ID)
	fmt.Fprintf(&b, "captured_utc: %s\n", time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "repo_commit: %s\n", orUnknown(cfg.repoCommit))
	fmt.Fprintf(&b, "plan_commit: %s\n", orUnknown(cfg.planCommit))
	fmt.Fprintf(&b, "plan_sha256: %s\n", orUnknown(cfg.planSHA256))
	fmt.Fprintf(&b, "target_identity: %s\n", orUnknown(res.Command))
	fmt.Fprintf(&b, "captured_by: %s\n", cfg.capturedBy)
	fmt.Fprintf(&b, "command: %s\n", commandLine(cfg, res.ID))
	fmt.Fprintf(&b, "exit_status: %d\n", exitStatus(res))
	fmt.Fprintf(&b, "proof_class: live\n")
	fmt.Fprintf(&b, "result: %s\n", res.Result)
	fmt.Fprintf(&b, "limitations: %s\n", limitations(cfg, res))
	fmt.Fprintf(&b, "duration: %s\n", res.Duration.Round(time.Millisecond))
	fmt.Fprintf(&b, "\n%s\n\n", c.title)
	for _, line := range res.Output {
		fmt.Fprintf(&b, "%s\n", line)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// commandLine reproduces the invocation with credentials redacted. The
// environment variables are named, never their values.
func commandLine(cfg config, id string) string {
	parts := []string{
		"MINIO_ROOT_USER=<redacted> MINIO_ROOT_PASSWORD=<redacted>",
		"gate13-minio-acceptance",
		"-check " + id,
		"-endpoint " + cfg.endpoint,
		"-namespace " + cfg.namespace,
		"-bucket " + cfg.bucket,
	}
	if cfg.caCertFile != "" {
		parts = append(parts, "-ca-cert "+cfg.caCertFile)
	}
	if cfg.insecure {
		parts = append(parts, "-insecure")
	}
	if cfg.allowDisrupt {
		parts = append(parts, "-allow-disruption")
	}
	return strings.Join(parts, " ")
}

func limitations(cfg config, res result) string {
	var notes []string
	if cfg.insecure {
		notes = append(notes, "TLS verification was disabled (-insecure), so this run proves nothing about the server certificate")
	}
	if cfg.dialOverride != "" {
		notes = append(notes, "run from outside the cluster through a forwarded port ("+cfg.dialOverride+"): TLS was still verified against "+cfg.endpoint+", but cluster DNS, NetworkPolicy on the path to MinIO, and Service load-balancing were not exercised, and a port-forward pins one backing pod")
	}
	if res.Limitations != "" {
		notes = append(notes, res.Limitations)
	}
	if len(notes) == 0 {
		return "none identified"
	}
	return strings.Join(notes, "; ")
}

// gateOf takes the gate number from a check id ("G22-C7" -> "22"). The
// harness carries Gate 22's checks as well as Gate 13's, and a hardcoded
// gate number filed Gate 22's evidence as Gate 13's.
func gateOf(id string) string {
	num, _, ok := strings.Cut(strings.TrimPrefix(strings.ToUpper(id), "G"), "-")
	if !ok || num == "" || strings.Trim(num, "0123456789") != "" {
		return "UNKNOWN"
	}
	if t := strings.TrimLeft(num, "0"); t != "" {
		return t
	}
	return "0"
}

// exitStatus is what this check contributes to the process exit: the
// harness exits non-zero when any selected check is not PASS. Nothing set
// result.ExitStatus, so a FAIL was recorded as exit_status 0.
func exitStatus(res result) int {
	if res.ExitStatus != 0 {
		return res.ExitStatus
	}
	if res.Result != "PASS" {
		return 1
	}
	return 0
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "UNKNOWN"
	}
	return s
}

// selectChecks resolves the -check flag to an ordered list.
func selectChecks(all []check, spec string) ([]check, error) {
	if strings.TrimSpace(spec) == "" || strings.EqualFold(spec, "all") {
		return all, nil
	}
	byID := map[string]check{}
	for _, c := range all {
		byID[strings.ToUpper(c.id)] = c
	}
	var out []check
	var missing []string
	for _, raw := range strings.Split(spec, ",") {
		id := strings.ToUpper(strings.TrimSpace(raw))
		if id == "" {
			continue
		}
		c, ok := byID[id]
		if !ok {
			missing = append(missing, id)
			continue
		}
		out = append(out, c)
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("unknown check(s): %s", strings.Join(missing, ", "))
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no checks selected by %q", spec)
	}
	// Keep the plan's order regardless of the order they were listed in: a
	// heal check that ran before the failure check would prove nothing.
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out, nil
}
