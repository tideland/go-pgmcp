// Command traceability verifies Go source documentation, traceability
// references, requirement coverage, decision records, repository
// structure and Markdown links of a PgMCP repository.
//
// It prints violations to stderr and the coverage report to stdout when
// requested. The exit status is 0 on success, 1 when violations were
// found and 2 on usage or I/O errors.
//
// Implements: J-01@1/FR-12, J-01@1/FR-13, J-01@1/FR-14, J-01@1/FR-15, J-01@1/NFR-03
//
// Follows: ADR-01@1, ADR-04@1
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"tideland.dev/go/pgmcp/development/tools/traceability/internal/checker"
)

// main runs the tool with the process arguments and exits with its status.
//
// Implements: J-01@1/FR-15
//
// Follows: ADR-04@1
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the tool and returns the process exit status.
//
// Implements: J-01@1/FR-14, J-01@1/FR-15
//
// Follows: ADR-04@1
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("traceability", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "repository root directory")
	report := fs.Bool("report", false, "print the requirement coverage report")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	res, err := checker.Run(*root)
	if err != nil {
		fmt.Fprintf(stderr, "traceability: %v\n", err)
		return 2
	}
	if *report {
		printReport(stdout, res)
	}
	for _, v := range res.Violations {
		fmt.Fprintln(stderr, v)
	}
	if len(res.Violations) > 0 {
		fmt.Fprintf(stderr, "traceability: %d violation(s)\n", len(res.Violations))
		return 1
	}
	fmt.Fprintln(stdout, "traceability: ok")
	return 0
}

// printReport writes the coverage table to w.
//
// Implements: J-01@1/FR-14, J-01@1/NFR-05
//
// Follows: ADR-04@1
func printReport(w io.Writer, res *checker.Result) {
	fmt.Fprintf(w, "%-24s %-12s %s\n", "REQUIREMENT", "IMPLEMENTED", "VERIFIED")
	for _, c := range res.Coverage {
		fmt.Fprintf(w, "%-24s %-12s %s\n", c.Req, yesNo(c.Implemented), yesNo(c.Verified))
	}
}

// yesNo renders a boolean for the coverage report.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-04@1
func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
