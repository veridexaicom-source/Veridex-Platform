// hashpw reads one password from stdin and prints its bcrypt hash, produced
// by the service's own auth.HashPassword (same cost and library), so an
// operator script can seed an account without the password ever reaching
// the cluster. Workstation tool only: it is not built into the image.
//
//	<password on stdin> | go run ./cmd/hashpw
//
// The password is read from stdin, never from arguments (which other local
// processes can see). Only the hash is written to stdout.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "hashpw:", err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer) error {
	line, err := bufio.NewReader(io.LimitReader(in, 1024)).ReadString('\n')
	if err != nil && err != io.EOF {
		return fmt.Errorf("read stdin: %w", err)
	}
	password := strings.TrimRight(line, "\r\n")
	if err := auth.ValidatePasswordStrength(password); err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if !auth.VerifyPassword(hash, password) {
		return fmt.Errorf("self-check failed: hash does not verify")
	}
	_, err = fmt.Fprintln(out, hash)
	return err
}
