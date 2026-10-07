// Command check-subjects is the plan D9 CI check for an adopting service:
//
//	check-subjects -declarations services/nats-jetstream/declarations \
//	    -user <service NATS user> -subjects <file, one subject per line>
//
// The service produces the subjects file from its registry
// (outbox.Registry.Subjects). Exit 0 only if every subject maps to exactly one
// declared stream, is in the user's publish list, and in no other user's.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/veridexaicom-source/veridex-platform/packages/go/outbox"
)

func main() {
	dir := flag.String("declarations", "services/nats-jetstream/declarations", "declarations directory")
	user := flag.String("user", "", "the service's NATS user")
	file := flag.String("subjects", "", "file with one subject per line")
	flag.Parse()
	if *user == "" || *file == "" {
		fmt.Fprintln(os.Stderr, "check-subjects: -user and -subjects are required")
		os.Exit(2)
	}
	f, err := os.Open(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer f.Close()
	var subjects []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" && !strings.HasPrefix(s, "#") {
			subjects = append(subjects, s)
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(subjects) == 0 {
		fmt.Fprintln(os.Stderr, "check-subjects: no subjects in", *file)
		os.Exit(2)
	}
	streams, users, err := outbox.LoadDeclarations(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := outbox.CheckSubjects(subjects, *user, streams, users); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("check-subjects: %d subjects OK for user %s\n", len(subjects), *user)
}
