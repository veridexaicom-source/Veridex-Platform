// Command gate14-data-worker is the in-cluster client side of Gate 14
// acceptance checks G14-C1 to G14-C4, the NATS recovery test of G14-E5
// and the O10 bound checks G14-B3, B4, B5 and B7
// (docs/evidence/gates/gate-14/acceptance-spec.md). The operator-side
// harness, tools/gate14-data-harness, creates one short-lived Job per step,
// in the namespace of the service the step talks to, and reads the single
// result line the step prints.
//
// Every subcommand:
//   - talks to exactly one service, as its gate14 test user, over TLS that
//     is verified against that service's own CA (a CA file is required;
//     there is no way to turn verification off);
//   - reads its password from the environment, never from a flag;
//   - prints exactly one line "G14RESULT <json>" on success, or
//     "G14ERROR <json>" and exit status 1 on failure. Nothing else it prints
//     is evidence. The one exception is nats-e5, which also prints one
//     "G14E5LEADER <server>" line mid-run: the harness deletes that
//     server's pod.
//
// Subcommands:
//
//	pg-insert          insert one marker row, report its WAL file
//	pg-point           choose restore target T >= 2 s after marker A, insert B
//	pg-fingerprint     count and md5 over g14_markers
//	pg-restore-verify  markers A/B, count and md5 in a restored cluster
//	nats-c3            the whole of G14-C3 (stream, publish, redelivery)
//	nats-e5            the NATS recovery test of G14-E5 (leader loss)
//	nats-fingerprint   messages/first/last of every G14_* stream
//	redis-write        write N keys and confirm all N exist
//	redis-exists       count how many of the N keys exist
//	pg-b3              G14-B3 probes: plaintext, verified TLS, wrong password
//	nats-b4            G14-B4 probes: no credentials, plaintext, wrong
//	                   password, publish, monitoring HTTP vs HTTPS
//	redis-b5           G14-B5 probes: plaintext, no auth, default user,
//	                   TLS 1.2, gate14 over TLS 1.3
//	nats-streams       every stream name in gate14's account (G14-B7)
//
// The B subcommands only observe; the harness judges every clause.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

const (
	resultPrefix = "G14RESULT "
	errorPrefix  = "G14ERROR "
)

// nonceRE is the run nonce the harness generates: a UTC timestamp plus
// 8 random hex characters (acceptance spec, "Run isolation").
var nonceRE = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}Z-[0-9a-f]{8}$`)

type subcommand func(ctx context.Context, args []string) (any, error)

var subcommands = map[string]subcommand{
	"pg-insert":         runPGInsert,
	"pg-point":          runPGPoint,
	"pg-fingerprint":    runPGFingerprint,
	"pg-restore-verify": runPGRestoreVerify,
	"nats-c3":           runNATSC3,
	"nats-e5":           runNATSE5,
	"nats-fingerprint":  runNATSFingerprint,
	"redis-write":       runRedisWrite,
	"redis-exists":      runRedisExists,
	"pg-b3":             runPGB3,
	"nats-b4":           runNATSB4,
	"redis-b5":          runRedisB5,
	"nats-streams":      runNATSStreams,
}

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout))
}

func dispatch(args []string, out io.Writer) int {
	if len(args) == 0 {
		return emitError(out, fmt.Errorf("usage: gate14-data-worker <%s> [flags]", strings.Join(subcommandNames(), "|")))
	}
	cmd, ok := subcommands[args[0]]
	if !ok {
		return emitError(out, fmt.Errorf("unknown subcommand %q", args[0]))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The Job's activeDeadlineSeconds is the outer bound; this keeps a hung
	// connection from outliving the check it belongs to.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	res, err := cmd(ctx, args[1:])
	if err != nil {
		return emitError(out, err)
	}
	b, err := json.Marshal(res)
	if err != nil {
		return emitError(out, err)
	}
	fmt.Fprintln(out, resultPrefix+string(b))
	return 0
}

func emitError(out io.Writer, err error) int {
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	fmt.Fprintln(out, errorPrefix+string(b))
	return 1
}

func subcommandNames() []string {
	names := make([]string, 0, len(subcommands))
	for n := range subcommands {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func checkNonce(n string) error {
	if !nonceRE.MatchString(n) {
		return fmt.Errorf("-nonce %q is not <YYYYMMDDTHHMMSSZ>-<8 hex>", n)
	}
	return nil
}

// secretEnv returns a required credential from the environment. The error
// names the variable, never a value.
func secretEnv(name string) (string, error) {
	v := os.Getenv(name)
	if v == "" {
		return "", fmt.Errorf("environment variable %s is not set", name)
	}
	return v, nil
}

func required(flags map[string]string) error {
	var missing []string
	for name, v := range flags {
		if v == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return errors.New("required: " + strings.Join(missing, ", "))
	}
	return nil
}
