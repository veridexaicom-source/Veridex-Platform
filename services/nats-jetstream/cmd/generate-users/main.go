// Command generate-users renders the nats.conf accounts.APP.users array from
// the committed stream, consumer and user declarations. It prints JSON to
// stdout and lists the Secret keys the operator must seal. It never writes a
// secret value.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
)

func main() {
	dir := os.Getenv("DECLARATIONS_DIR")
	if dir == "" {
		dir = "declarations"
	}

	streams, err := declarations.LoadStreams(dir + "/streams")
	if err != nil {
		fmt.Fprintln(os.Stderr, "load streams:", err)
		os.Exit(1)
	}
	if err := declarations.ValidateStreams(streams); err != nil {
		fmt.Fprintln(os.Stderr, "invalid streams:", err)
		os.Exit(1)
	}
	consumers, err := declarations.LoadConsumers(dir + "/consumers")
	if err != nil {
		fmt.Fprintln(os.Stderr, "load consumers:", err)
		os.Exit(1)
	}
	if err := declarations.ValidateConsumers(consumers, streams); err != nil {
		fmt.Fprintln(os.Stderr, "invalid consumers:", err)
		os.Exit(1)
	}
	users, err := declarations.LoadUsers(dir + "/users")
	if err != nil {
		fmt.Fprintln(os.Stderr, "load users:", err)
		os.Exit(1)
	}

	generated, keys, err := declarations.GenerateUsers(streams, consumers, users)
	if err != nil {
		fmt.Fprintln(os.Stderr, "generate users:", err)
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false) // keep ">" literal in subject wildcards
	enc.SetIndent("", "  ")
	if err := enc.Encode(generated); err != nil {
		fmt.Fprintln(os.Stderr, "marshal users:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "secret keys to seal:", keys)
}
