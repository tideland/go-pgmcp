// Command pgmcp is the PostgreSQL MCP server executable.
//
// The entry point is limited to process-level concerns: signal handling,
// error reporting and exit-code mapping. Behavior lives in
// internal/application.
//
// Implements: J-01@1/FR-05, J-01@1/CON-01
//
// Follows: ADR-02@1
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"tideland.dev/go/pgmcp/internal/application"
)

// main runs the application under a context that is cancelled by SIGINT or
// SIGTERM and terminates the process with the mapped exit code. It is the
// only place that writes errors to stderr and calls os.Exit.
//
// Implements: J-01@1/FR-03, J-01@1/FR-04, J-01@1/FR-05, J-01@1/FR-06
//
// Satisfies: J-01@1/AC-03
//
// Follows: ADR-02@1
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := application.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv)
	stop()

	if err != nil {
		fmt.Fprintf(os.Stderr, "pgmcp: %v\n", err)
		var usage *application.UsageError
		if errors.As(err, &usage) {
			fmt.Fprintln(os.Stderr, "Try 'pgmcp --help' for usage.")
		}
	}
	os.Exit(application.ExitCode(err))
}
