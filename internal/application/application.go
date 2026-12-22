// Package application implements the pgmcp command-line application:
// argument handling, version reporting, lifecycle and error conventions.
//
// The package is the only place that knows how arguments are interpreted;
// cmd/pgmcp merely wires process-level concerns such as signals and exit
// codes around it.
//
// Implements: J-01@1/FR-01, J-01@1/FR-02, J-01@1/FR-03, J-01@1/FR-05, J-01@1/FR-06
//
// Follows: ADR-02@1
package application

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
)

// version is the application version. It is replaced at build time with
// -ldflags "-X tideland.dev/go/pgmcp/internal/application.version=...".
//
// Implements: J-01@1/FR-02
//
// Follows: ADR-02@1, ADR-05@1
var version = "dev"

// Process exit codes of the application.
const (
	// ExitOK signals successful termination.
	//
	// Implements: J-01@1/FR-04
	//
	// Follows: ADR-02@1
	ExitOK = 0

	// ExitFailure signals a runtime failure.
	//
	// Implements: J-01@1/FR-04
	//
	// Follows: ADR-02@1
	ExitFailure = 1

	// ExitUsage signals invalid command-line usage.
	//
	// Implements: J-01@1/FR-04
	//
	// Follows: ADR-02@1
	ExitUsage = 2
)

// UsageError reports invalid command-line usage. It is matched with
// errors.As and results in ExitUsage.
//
// Implements: J-01@1/FR-03, J-01@1/FR-06
//
// Follows: ADR-02@1
type UsageError struct {
	// Err describes what is wrong with the invocation.
	Err error
}

// Error returns the description of the usage problem.
//
// Implements: J-01@1/FR-03, J-01@1/FR-06
//
// Follows: ADR-02@1
func (e *UsageError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the underlying error to support errors.Is and errors.As.
//
// Implements: J-01@1/FR-06
//
// Follows: ADR-02@1
func (e *UsageError) Unwrap() error {
	return e.Err
}

// Version returns the application version.
//
// Implements: J-01@1/FR-02
//
// Follows: ADR-02@1
func Version() string {
	return version
}

// ExitCode maps an error returned by Run to a process exit code: nil is
// ExitOK, a UsageError is ExitUsage and every other error is ExitFailure.
//
// Implements: J-01@1/FR-04, J-01@1/FR-06
//
// Follows: ADR-02@1
func ExitCode(err error) int {
	var usage *UsageError
	switch {
	case err == nil:
		return ExitOK
	case errors.As(err, &usage):
		return ExitUsage
	default:
		return ExitFailure
	}
}

// Run executes the application with the given arguments, which exclude the
// program name. Regular output goes to stdout, usage diagnostics are left
// to the caller via the returned error and nothing is written to stderr by
// Run itself. A cancelled ctx makes Run return the context's error. Run
// owns no resources beyond its own call and starts no goroutines.
//
// Implements: J-01@1/FR-01, J-01@1/FR-02, J-01@1/FR-03, J-01@1/FR-05, J-01@1/FR-06, J-01@1/NFR-01
//
// Follows: ADR-02@1
func Run(ctx context.Context, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("pgmcp", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	showVersion := fs.Bool("version", false, "print the version and exit")
	showHelp := fs.Bool("help", false, "print this help and exit")
	fs.BoolVar(showHelp, "h", false, "print this help and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return writeUsage(stdout)
		}
		return &UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return &UsageError{Err: fmt.Errorf("unexpected argument %q", fs.Arg(0))}
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("run: %w", err)
	}

	switch {
	case *showHelp:
		return writeUsage(stdout)
	case *showVersion:
		_, err := fmt.Fprintf(stdout, "pgmcp %s\n", version)
		return wrapWrite(err)
	default:
		_, err := fmt.Fprintf(stdout, "pgmcp %s: no operations available yet, see --help\n", version)
		return wrapWrite(err)
	}
}

// usageText is the command-line help text.
//
// Implements: J-01@1/FR-01
//
// Follows: ADR-02@1
const usageText = `Usage: pgmcp [options]

PgMCP provides controlled access to PostgreSQL through the Model Context
Protocol.

Options:
  -h, --help     print this help and exit
      --version  print the version and exit

Exit codes:
  0  success
  1  runtime failure
  2  usage error
`

// writeUsage writes the help text to w.
//
// Implements: J-01@1/FR-01
//
// Follows: ADR-02@1
func writeUsage(w io.Writer) error {
	_, err := io.WriteString(w, usageText)
	return wrapWrite(err)
}

// wrapWrite adds context to a failed write to the output stream.
//
// Implements: J-01@1/FR-06
//
// Follows: ADR-02@1
func wrapWrite(err error) error {
	if err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}
