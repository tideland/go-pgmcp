package main

import (
	"bytes"
	"os"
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

// TestCommandLineConfiguration verifies configuration handling on the
// built executable: missing configuration, invalid file and an unreachable
// database with the exit codes of FR-10 and without leaking credentials.
// A failed server start must not write to standard output.
//
// Verifies: J-02@1/FR-01, J-02@1/FR-10, J-02@1/FR-11, J-02@1/FR-14, J-02@1/NFR-01, J-02@1/AC-06, J-02@1/AC-08, J-03@1/FR-01, J-03@1/AC-01
func TestCommandLineConfiguration(t *testing.T) {
	bin := buildBinary(t, "")
	dir := t.TempDir()
	good := filepath.Join(dir, "good.toml")
	bad := filepath.Join(dir, "bad.toml")
	if err := os.WriteFile(good, []byte("[database]\nhost = \"127.0.0.1\"\nport = 1\ndbname = \"a\"\nsslmode = \"disable\"\nconnect_timeout = \"2s\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("[database]\nbogus = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	run := func(args ...string) (string, string, int) {
		cmd := exec.Command(bin, args...)
		cmd.Env = []string{"PGPASSWORD=pw-sentinel"}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		code := 0
		if err := cmd.Run(); err != nil {
			code = err.(*exec.ExitError).ExitCode()
		}
		return stdout.String(), stderr.String(), code
	}

	if _, stderr, code := run(); code != 2 || !strings.Contains(stderr, "--config") {
		t.Errorf("no config: code %d, stderr %q", code, stderr)
	}
	if _, stderr, code := run("--config", bad); code != 2 || !strings.Contains(stderr, "database.bogus") {
		t.Errorf("bad config: code %d, stderr %q", code, stderr)
	}
	if stdout, stderr, code := run("--config", good); code != 1 || stdout != "" || strings.Contains(stderr, "pw-sentinel") {
		t.Errorf("server start with unreachable database: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if stdout, stderr, code := run("--config", good, "--check"); code != 1 || stdout != "" || strings.Contains(stderr, "pw-sentinel") {
		t.Errorf("check: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if stdout, _, code := run("--version"); code != 0 || !strings.HasPrefix(stdout, "pgmcp ") {
		t.Errorf("version without configuration: code %d, stdout %q", code, stdout)
	}
}
