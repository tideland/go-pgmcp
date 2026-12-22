package application

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

// failWriter is a writer whose writes always fail.
//
// Verifies: J-01@1/FR-06
type failWriter struct{}

// Write always returns an error.
//
// Verifies: J-01@1/FR-06
func (failWriter) Write([]byte) (int, error) {
	return 0, errors.New("broken pipe")
}

// TestRun verifies help, version, invalid arguments and the default
// behavior including exit codes.
//
// Verifies: J-01@1/FR-01, J-01@1/FR-02, J-01@1/FR-03, J-01@1/FR-04, J-01@1/NFR-01, J-01@1/AC-01, J-01@1/AC-02, J-01@1/AC-03
func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
	}{
		{"help long", []string{"--help"}, ExitOK, "Usage: pgmcp"},
		{"help short", []string{"-h"}, ExitOK, "Usage: pgmcp"},
		{"version", []string{"--version"}, ExitOK, "pgmcp dev\n"},
		{"default", nil, ExitOK, "no operations available"},
		{"unknown option", []string{"--bogus"}, ExitUsage, ""},
		{"positional", []string{"extra"}, ExitUsage, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Run(context.Background(), tt.args, &out)
			if got := ExitCode(err); got != tt.wantCode {
				t.Fatalf("exit code = %d, want %d (err %v)", got, tt.wantCode, err)
			}
			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("stdout = %q, want it to contain %q", out.String(), tt.wantOut)
			}
			if tt.wantCode == ExitUsage && out.Len() != 0 {
				t.Errorf("stdout = %q, want empty on usage error", out.String())
			}
		})
	}
}

// TestRunCancelled verifies that a cancelled context ends Run with a
// failure that wraps the context error.
//
// Verifies: J-01@1/FR-05, J-01@1/AC-04
func TestRunCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Run(ctx, nil, &bytes.Buffer{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if ExitCode(err) != ExitFailure {
		t.Errorf("exit code = %d, want %d", ExitCode(err), ExitFailure)
	}
}

// TestRunWriteFailure verifies that output errors are wrapped and map to a
// runtime failure.
//
// Verifies: J-01@1/FR-06, J-01@1/AC-04
func TestRunWriteFailure(t *testing.T) {
	err := Run(context.Background(), []string{"--version"}, failWriter{})
	if err == nil || ExitCode(err) != ExitFailure {
		t.Fatalf("err = %v, want runtime failure", err)
	}
}

// TestUsageErrorUnwrap verifies that UsageError supports errors.Is.
//
// Verifies: J-01@1/FR-06
func TestUsageErrorUnwrap(t *testing.T) {
	base := errors.New("base")
	err := error(&UsageError{Err: base})
	if !errors.Is(err, base) {
		t.Error("errors.Is did not find the wrapped error")
	}
	if err.Error() != "base" {
		t.Errorf("Error() = %q, want %q", err.Error(), "base")
	}
}
