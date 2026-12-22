package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildBinary compiles the pgmcp executable with the given extra linker
// flags into a temporary directory and returns its path.
//
// Verifies: J-01@1/CON-01
func buildBinary(t *testing.T, ldflags string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "pgmcp")
	args := []string{"build", "-o", bin}
	if ldflags != "" {
		args = append(args, "-ldflags", ldflags)
	}
	args = append(args, ".")
	if out, err := exec.Command("go", args...).CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return bin
}

// runBinary executes bin and returns stdout, stderr and the exit code.
//
// Verifies: J-01@1/FR-04
func runBinary(t *testing.T, bin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run failed: %v", err)
		}
		code = ee.ExitCode()
	}
	return stdout.String(), stderr.String(), code
}

// TestCommandLine verifies help, version, injected version and invalid
// arguments on the built executable without any PostgreSQL or MCP peer.
//
// Verifies: J-01@1/FR-01, J-01@1/FR-02, J-01@1/FR-03, J-01@1/FR-04, J-01@1/NFR-01, J-01@1/AC-01, J-01@1/AC-02, J-01@1/AC-03
func TestCommandLine(t *testing.T) {
	bin := buildBinary(t, "")

	stdout, _, code := runBinary(t, bin, "--help")
	if code != 0 || !strings.Contains(stdout, "Usage: pgmcp") {
		t.Errorf("--help: code %d, stdout %q", code, stdout)
	}

	stdout, _, code = runBinary(t, bin, "--version")
	if code != 0 || stdout != "pgmcp dev\n" {
		t.Errorf("--version: code %d, stdout %q", code, stdout)
	}

	stdout, stderr, code := runBinary(t, bin, "--bogus")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "Try 'pgmcp --help'") {
		t.Errorf("--bogus: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	stdout, stderr, code = runBinary(t, bin, "extra")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "unexpected argument") {
		t.Errorf("extra: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// TestInjectedVersion verifies that the version can be set at link time.
//
// Verifies: J-01@1/FR-02, J-01@1/AC-02
func TestInjectedVersion(t *testing.T) {
	bin := buildBinary(t, "-X tideland.dev/go/pgmcp/internal/application.version=v9.9.9")
	stdout, _, code := runBinary(t, bin, "--version")
	if code != 0 || stdout != "pgmcp v9.9.9\n" {
		t.Errorf("code %d, stdout %q", code, stdout)
	}
}
