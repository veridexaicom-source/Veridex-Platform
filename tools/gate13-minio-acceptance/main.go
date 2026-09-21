// Command gate13-minio-acceptance runs Gate 13's acceptance evidence against
// a live four-domain MinIO server set and writes one evidence file per check
// in the format .claude/skills/veridex-gate/SKILL.md section 5 requires.
//
// The plan's acceptance evidence for Gate 13 is:
//
//	Topology assertion; write/read/delete; multipart test; hard-stop one
//	instance during I/O; read/write continues; restore; heal completes;
//	checksum and object count match.
//
// Each clause is one check:
//
//	G13-C1  topology assertion        four pods, four distinct nodes, four
//	                                  distinct local paths, one server set
//	G13-C2  write / read / delete     round trip with content verification
//	G13-C3  multipart                 an upload large enough to be split
//	G13-C4  hard-stop during I/O      one instance killed mid-write; reads
//	                                  and writes continue on the survivors
//	G13-C5  restore and heal          the stopped instance returns and the
//	                                  set reports healthy again
//	G13-C6  checksum and object count every object written is still present
//	                                  and byte-identical afterwards
//
// C4 is destructive: it deletes a running pod while data is in flight. It is
// refused unless -allow-disruption is passed, because the skill (section 6)
// requires explicit authorization for a destructive test and a flag is the
// narrowest place to record that the operator gave it.
//
// Credentials are read from MINIO_ROOT_USER and MINIO_ROOT_PASSWORD, never
// from flags: a flag value is visible in the process list and would land in
// the shell history that evidence capture copies verbatim.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// config is the whole runtime configuration, resolved once in main and passed
// to every check so a check never reads a flag or an environment variable on
// its own.
type config struct {
	endpoint       string
	namespace      string
	statefulSet    string
	bucket         string
	kubeconfig     string
	kubeContext    string
	caCertFile     string
	dialOverride   string
	insecure       bool
	outDir         string
	only           string
	allowDisrupt   bool
	repoCommit     string
	planCommit     string
	planSHA256     string
	capturedBy     string
	timeout        time.Duration
	accessKey      string
	secretKey      string
	objectCount    int
	multipartSize  int64
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "gate13-minio-acceptance: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config{}

	flag.StringVar(&cfg.endpoint, "endpoint", "minio.veridex-object.svc.cluster.local:9000",
		"S3 endpoint host:port of the MinIO service")
	flag.StringVar(&cfg.namespace, "namespace", "veridex-object",
		"namespace holding the MinIO StatefulSet")
	flag.StringVar(&cfg.statefulSet, "statefulset", "minio",
		"name of the MinIO StatefulSet")
	flag.StringVar(&cfg.bucket, "bucket", "gate13-acceptance",
		"bucket the checks write to; created if absent, and it must not be a production bucket")
	flag.StringVar(&cfg.kubeconfig, "kubeconfig", "",
		"path to a kubeconfig (default: $KUBECONFIG, then in-cluster config)")
	flag.StringVar(&cfg.kubeContext, "context", "",
		"kubeconfig context to use (default: current-context)")
	flag.StringVar(&cfg.caCertFile, "ca-cert", "",
		"PEM file holding the MinIO CA; required unless -insecure is set")
	flag.StringVar(&cfg.dialOverride, "dial-override", "",
		"send TCP to this host:port (e.g. 127.0.0.1:9000 via kubectl port-forward) while still verifying TLS against -endpoint's name; for running outside the cluster without -insecure")
	flag.BoolVar(&cfg.insecure, "insecure", false,
		"skip MinIO TLS verification (never use for evidence: it proves nothing about TLS)")
	flag.StringVar(&cfg.outDir, "out", "",
		"directory to write evidence files into; if empty, results go to stdout only")
	flag.StringVar(&cfg.only, "check", "all",
		"which check to run: all, or a comma-separated list such as G13-C1,G13-C2")
	flag.BoolVar(&cfg.allowDisrupt, "allow-disruption", false,
		"authorize the destructive checks (G13-C4 deletes a running MinIO pod during I/O)")
	flag.StringVar(&cfg.repoCommit, "repo-commit", "",
		"commit the tested state was built from, recorded in every evidence file")
	flag.StringVar(&cfg.planCommit, "plan-commit", "",
		"plan commit, recorded in every evidence file")
	flag.StringVar(&cfg.planSHA256, "plan-sha256", "",
		"plan sha256, recorded in every evidence file")
	flag.StringVar(&cfg.capturedBy, "captured-by", "agent",
		"agent or operator-captured")
	flag.DurationVar(&cfg.timeout, "timeout", 20*time.Minute,
		"overall deadline for the whole run")
	flag.IntVar(&cfg.objectCount, "objects", 40,
		"how many objects the data-plane checks write")
	flag.Int64Var(&cfg.multipartSize, "multipart-size", 48<<20,
		"size in bytes of the multipart test object; must exceed the 16 MiB part size to split")
	flag.Parse()

	cfg.accessKey = os.Getenv("MINIO_ROOT_USER")
	cfg.secretKey = os.Getenv("MINIO_ROOT_PASSWORD")
	if cfg.accessKey == "" || cfg.secretKey == "" {
		return errors.New("MINIO_ROOT_USER and MINIO_ROOT_PASSWORD must both be set in the environment")
	}
	if cfg.caCertFile == "" && !cfg.insecure {
		return errors.New("-ca-cert is required (or -insecure, which makes the run unusable as TLS evidence)")
	}
	if cfg.multipartSize <= 16<<20 {
		return fmt.Errorf("-multipart-size %d is not larger than the 16 MiB minimum part size, so the upload would not be split and G13-C3 would prove nothing", cfg.multipartSize)
	}
	if cfg.outDir != "" {
		if err := os.MkdirAll(cfg.outDir, 0o755); err != nil {
			return fmt.Errorf("create evidence directory: %w", err)
		}
	}

	// Ctrl-C must not leave a killed pod behind without a record, so the
	// context is cancelled rather than the process torn down.
	ctx, cancel := context.WithTimeout(context.Background(), cfg.timeout)
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-sigCh:
			fmt.Fprintln(os.Stderr, "interrupted: cancelling in-flight checks")
			cancel()
		case <-ctx.Done():
		}
	}()

	reg := checks()
	selected, err := selectChecks(reg, cfg.only)
	if err != nil {
		return err
	}

	runner, err := newRunner(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	var failed []string
	for _, c := range selected {
		if c.destructive && !cfg.allowDisrupt {
			res := result{
				ID:          c.id,
				Result:      "BLOCKED",
				Limitations: "destructive check not authorized: rerun with -allow-disruption once the operator has approved it (skill section 6)",
			}
			report(cfg, c, res)
			failed = append(failed, c.id)
			continue
		}
		start := time.Now()
		res := c.fn(ctx, runner)
		res.ID = c.id
		res.Duration = time.Since(start)
		report(cfg, c, res)
		if res.Result != "PASS" {
			failed = append(failed, c.id)
		}
	}

	fmt.Println()
	if len(failed) > 0 {
		sort.Strings(failed)
		return fmt.Errorf("not every check passed: %s", strings.Join(failed, ", "))
	}
	fmt.Println("every selected check PASSED")
	return nil
}

// report prints a check's outcome and, when -out was given, writes the
// evidence file the skill's section 5 requires.
func report(cfg config, c check, res result) {
	fmt.Printf("%-8s %-7s %s\n", res.ID, res.Result, c.title)
	for _, line := range res.Output {
		fmt.Printf("           %s\n", line)
	}
	if cfg.outDir == "" {
		return
	}
	name := strings.ToLower(res.ID) + ".txt"
	path := filepath.Join(cfg.outDir, name)
	if err := writeEvidence(path, cfg, c, res); err != nil {
		fmt.Fprintf(os.Stderr, "write evidence for %s: %v\n", res.ID, err)
	}
}
