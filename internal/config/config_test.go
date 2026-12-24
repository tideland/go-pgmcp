package config

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// env returns an Environment backed by a map.
//
// Verifies: J-02@1/FR-04
func env(m map[string]string) Environment {
	return func(k string) string { return m[k] }
}

// TestParseDefaults verifies defaults, the file-over-PG*-environment
// precedence and the sslmode policy for local and remote hosts.
//
// Verifies: J-02@1/FR-02, J-02@1/FR-05, J-02@1/FR-06, J-02@1/AC-01, J-02@1/AC-04
func TestParseDefaults(t *testing.T) {
	cfg, err := Parse("[database]\ndbname = \"app\"\n", "t.toml", env(map[string]string{"PGUSER": "envuser", "PGHOST": "db.example.org"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Log.Level != "info" || cfg.Pool.MaxConns != 4 || cfg.Limits.StatementTimeout != 30*time.Second ||
		cfg.Database.ConnectTimeout != 10*time.Second || cfg.Database.ApplicationName != "pgmcp" {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
	if cfg.Database.User != "envuser" || cfg.Database.SSLMode != "verify-full" {
		t.Errorf("environment/sslmode: %+v", cfg.Database)
	}

	cfg, err = Parse("[database]\ndbname = \"app\"\nuser = \"fileuser\"\nhost = \"127.0.0.1\"\n", "t.toml", env(map[string]string{"PGUSER": "envuser"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.User != "fileuser" || cfg.Database.SSLMode != "prefer" {
		t.Errorf("file precedence/local sslmode: %+v", cfg.Database)
	}
}

// TestParseValues verifies that all settings are read from the file.
//
// Verifies: J-02@1/FR-02, J-02@1/AC-01
func TestParseValues(t *testing.T) {
	const content = `
[log]
level = "debug"
format = "json"
[database]
host = "/var/run/postgresql"
port = 5433
dbname = "app"
user = "reader"
sslmode = "require"
application_name = "x"
connect_timeout = "3s"
[pool]
max_conns = 8
min_conns = 2
max_conn_lifetime = "1h"
[limits]
statement_timeout = "5s"
idle_in_transaction_session_timeout = "7s"
`
	cfg, err := Parse(content, "t.toml", nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Log.Format != "json" || cfg.Database.Port != 5433 || cfg.Database.SSLMode != "require" ||
		cfg.Pool.MinConns != 2 || cfg.Pool.MaxConnLifetime != time.Hour ||
		cfg.Limits.IdleInTransactionTimeout != 7*time.Second || cfg.Database.ConnectTimeout != 3*time.Second {
		t.Errorf("unexpected configuration: %+v", cfg)
	}
}

// TestParseViolations verifies that all violations are reported together
// with their keys.
//
// Verifies: J-02@1/FR-02, J-02@1/FR-03, J-02@1/FR-14, J-02@1/AC-02
func TestParseViolations(t *testing.T) {
	const content = `
bogus = 1
[extra]
a = 1
[log]
level = "loud"
[database]
sslmode = "maybe"
port = 70000
colour = "red"
connect_timeout = "soon"
[pool]
max_conns = 2
min_conns = 5
[limits]
statement_timeout = "-1s"
`
	_, err := Parse(content, "t.toml", nil)
	var ce *Error
	if !errors.As(err, &ce) {
		t.Fatalf("err = %v, want *Error", err)
	}
	for _, key := range []string{"bogus", "extra", "log.level", "database.sslmode", "database.port",
		"database.colour", "database.connect_timeout", "database.dbname", "pool.min_conns", "limits.statement_timeout"} {
		if !strings.Contains(ce.Error(), "  "+key+": ") {
			t.Errorf("missing violation for %q in:\n%v", key, ce)
		}
	}
	if !strings.Contains(ce.Error(), "t.toml") {
		t.Errorf("file name missing: %v", ce)
	}
}

// TestDiscoveryPageSizes verifies the defaults, the values and the
// validation of the discovery page sizes.
//
// Verifies: J-04@1/FR-04, J-04@1/FR-14, J-04@1/AC-03
func TestDiscoveryPageSizes(t *testing.T) {
	cfg, err := Parse("[database]\ndbname = \"a\"\n", "t.toml", nil)
	if err != nil || cfg.Discovery.DefaultPageSize != 50 || cfg.Discovery.MaxPageSize != 200 {
		t.Fatalf("defaults: %+v, %v", cfg, err)
	}
	cfg, err = Parse("[database]\ndbname = \"a\"\n[discovery]\ndefault_page_size = 10\nmax_page_size = 500\n", "t.toml", nil)
	if err != nil || cfg.Discovery.DefaultPageSize != 10 || cfg.Discovery.MaxPageSize != 500 {
		t.Fatalf("values: %+v, %v", cfg, err)
	}
	for _, sec := range []string{
		"max_page_size = 1001",
		"max_page_size = 0",
		"default_page_size = 300",
		"default_page_size = 0",
		"colour = 1",
	} {
		_, err := Parse("[database]\ndbname = \"a\"\n[discovery]\n"+sec+"\n", "t.toml", nil)
		var ce *Error
		if !errors.As(err, &ce) || !strings.Contains(ce.Error(), "discovery.") {
			t.Errorf("%s: err = %v, want discovery violation", sec, err)
		}
	}
}

// TestParseSyntaxError verifies that parse errors become configuration
// errors.
//
// Verifies: J-02@1/FR-03, J-02@1/AC-02
func TestParseSyntaxError(t *testing.T) {
	_, err := Parse("[database\n", "t.toml", nil)
	var ce *Error
	if !errors.As(err, &ce) {
		t.Fatalf("err = %v, want *Error", err)
	}
}

// TestPasswordRejected verifies that a password key in the file fails.
//
// Verifies: J-02@1/FR-04, J-02@1/AC-03
func TestPasswordRejected(t *testing.T) {
	_, err := Parse("[database]\ndbname = \"a\"\npassword = \"topsecret-sentinel\"\n", "t.toml", nil)
	if err == nil || !strings.Contains(err.Error(), "database.password") {
		t.Fatalf("err = %v, want password violation", err)
	}
	if strings.Contains(err.Error(), "topsecret-sentinel") {
		t.Errorf("error leaks the password: %v", err)
	}
}

// TestDatabaseURL verifies that DATABASE_URL overrides the file and that
// neither errors nor formatted values reveal the password.
//
// Verifies: J-02@1/FR-04, J-02@1/FR-11, J-02@1/AC-03
func TestDatabaseURL(t *testing.T) {
	const content = "[database]\nhost = \"filehost\"\ndbname = \"filedb\"\nuser = \"fileuser\"\n"
	cfg, err := Parse(content, "t.toml", env(map[string]string{
		"DATABASE_URL": "postgres://urluser:s3cret-sentinel@urlhost:6543/urldb?sslmode=require",
		"PGPASSWORD":   "other",
	}))
	if err != nil {
		t.Fatal(err)
	}
	d := cfg.Database
	if d.Host != "urlhost" || d.Port != 6543 || d.DBName != "urldb" || d.User != "urluser" ||
		d.SSLMode != "require" || d.Password.Reveal() != "s3cret-sentinel" {
		t.Errorf("override failed: %+v", d)
	}
	for _, s := range []string{fmt.Sprint(cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(s, "s3cret-sentinel") {
			t.Errorf("formatted configuration leaks the password: %s", s)
		}
	}

	_, err = Parse(content, "t.toml", env(map[string]string{"DATABASE_URL": "mysql://u:leaky-sentinel@h/d"}))
	if err == nil || strings.Contains(err.Error(), "leaky-sentinel") {
		t.Errorf("bad URL error = %v", err)
	}
}

// TestSecret verifies the redaction of all textual forms.
//
// Verifies: J-02@1/FR-11, J-02@1/FR-12, J-02@1/AC-03, J-02@1/AC-07
func TestSecret(t *testing.T) {
	s := Secret("sentinel")
	text, _ := s.MarshalText()
	for _, got := range []string{s.String(), s.GoString(), s.LogValue().String(), string(text), fmt.Sprintf("%v|%s|%q", s, s, s)} {
		if strings.Contains(got, "sentinel") {
			t.Errorf("secret leaked: %q", got)
		}
	}
	if s.Reveal() != "sentinel" || !s.Set() || Secret("").Set() {
		t.Error("Reveal/Set mismatch")
	}
}
