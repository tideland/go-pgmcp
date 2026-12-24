package application

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tideland.dev/go/pgmcp/internal/config"
	"tideland.dev/go/pgmcp/internal/postgres"
)

// noEnv is an empty environment.
//
// Verifies: J-02@1/FR-01
func noEnv(string) string { return "" }

// writeConfig writes content to a temporary configuration file.
//
// Verifies: J-02@1/FR-01
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pgmcp.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// validConfig is a configuration for an unreachable local server.
//
// Verifies: J-02@1/FR-10
const validConfig = `[log]
level = "debug"
[database]
host = "127.0.0.1"
port = 1
dbname = "app"
sslmode = "disable"
connect_timeout = "2s"
`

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
		{"no configuration", nil, ExitUsage, ""},
		{"unknown option", []string{"--bogus"}, ExitUsage, ""},
		{"positional", []string{"extra"}, ExitUsage, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Run(context.Background(), tt.args, strings.NewReader(""), &out, io.Discard, noEnv)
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
	err := Run(ctx, nil, strings.NewReader(""), &bytes.Buffer{}, io.Discard, noEnv)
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
	err := Run(context.Background(), []string{"--version"}, strings.NewReader(""), failWriter{}, io.Discard, noEnv)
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

// TestRunConfiguration verifies configuration selection, precedence of the
// option over PGMCP_CONFIG, validation errors and the log output.
//
// Verifies: J-02@1/FR-01, J-02@1/FR-03, J-02@1/FR-10, J-02@1/FR-11, J-02@1/FR-12, J-02@1/AC-01, J-02@1/AC-07
func TestRunConfiguration(t *testing.T) {
	good := writeConfig(t, validConfig)
	bad := writeConfig(t, "[database]\nbogus = 1\n")
	envOf := func(m map[string]string) config.Environment { return func(k string) string { return m[k] } }

	var out, logs bytes.Buffer
	err := Run(context.Background(), []string{"--config", good}, strings.NewReader(""), &out, &logs, envOf(map[string]string{
		"PGMCP_CONFIG": bad, "PGPASSWORD": "pw-sentinel",
	}))
	if !errors.Is(err, &postgres.Error{Kind: postgres.KindConnect}) || out.Len() != 0 {
		t.Fatalf("option must win over PGMCP_CONFIG: %v, %q", err, out.String())
	}
	if !strings.Contains(logs.String(), "configuration loaded") {
		t.Errorf("log output = %q", logs.String())
	}
	if strings.Contains(logs.String(), "pw-sentinel") {
		t.Errorf("logs leak the password: %q", logs.String())
	}

	err = Run(context.Background(), nil, strings.NewReader(""), &out, io.Discard, envOf(map[string]string{"PGMCP_CONFIG": bad}))
	var ce *config.Error
	if ExitCode(err) != ExitUsage || !errors.As(err, &ce) {
		t.Errorf("invalid configuration: %v (code %d)", err, ExitCode(err))
	}
	err = Run(context.Background(), []string{"--check"}, strings.NewReader(""), &out, io.Discard, noEnv)
	if ExitCode(err) != ExitUsage {
		t.Errorf("--check without configuration: %v", err)
	}
}

// TestRunCheckFailure verifies that an unreachable database yields a
// runtime failure that is classified and free of credentials.
//
// Verifies: J-02@1/FR-10, J-02@1/FR-11, J-02@1/FR-13, J-02@1/FR-14, J-02@1/AC-06
func TestRunCheckFailure(t *testing.T) {
	path := writeConfig(t, validConfig)
	env := func(k string) string {
		if k == "PGPASSWORD" {
			return "pw-sentinel"
		}
		return ""
	}
	var out, logs bytes.Buffer
	err := Run(context.Background(), []string{"--config", path, "--check"}, strings.NewReader(""), &out, &logs, env)
	if ExitCode(err) != ExitFailure || !errors.Is(err, &postgres.Error{Kind: postgres.KindConnect}) {
		t.Fatalf("err = %v (code %d), want connect failure", err, ExitCode(err))
	}
	if out.Len() != 0 || strings.Contains(err.Error()+logs.String(), "pw-sentinel") {
		t.Errorf("stdout %q, logs %q, err %v", out.String(), logs.String(), err)
	}
}

// TestNewLogger verifies level and format handling.
//
// Verifies: J-02@1/FR-12, J-02@1/AC-07
func TestNewLogger(t *testing.T) {
	var b bytes.Buffer
	l := newLogger(config.Log{Level: "warn", Format: "json"}, &b)
	l.Info("hidden")
	l.Warn("shown", "password", config.Secret("pw-sentinel"))
	got := b.String()
	if strings.Contains(got, "hidden") || !strings.Contains(got, `"msg":"shown"`) || strings.Contains(got, "pw-sentinel") {
		t.Errorf("log output = %q", got)
	}
}
