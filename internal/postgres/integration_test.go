//go:build integration

package postgres

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"tideland.dev/go/pgmcp/internal/config"
)

// integrationConfig builds a configuration from PGMCP_TEST_DSN or skips the
// test when it is not set.
//
// Verifies: J-02@1/NFR-03
func integrationConfig(t *testing.T) *config.Config {
	t.Helper()
	dsn := os.Getenv("PGMCP_TEST_DSN")
	if dsn == "" {
		t.Skip("PGMCP_TEST_DSN not set")
	}
	cfg, err := config.Parse("[database]\nsslmode = \"prefer\"\n", "integration", func(k string) string {
		if k == "DATABASE_URL" {
			return dsn
		}
		return ""
	})
	if err != nil {
		t.Fatalf("PGMCP_TEST_DSN: %v", err)
	}
	return cfg
}

// TestIntegrationCheck verifies the health check, the read-only session
// default and the applied timeouts against a real server.
//
// Verifies: J-02@1/FR-07, J-02@1/FR-08, J-02@1/FR-09, J-02@1/AC-04, J-02@1/AC-05
func TestIntegrationCheck(t *testing.T) {
	cfg := integrationConfig(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	p, err := Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	info, err := p.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if info.VersionNum < MinServerVersion || info.Database == "" || info.User == "" {
		t.Errorf("info = %+v", info)
	}

	for setting, want := range map[string]string{
		"default_transaction_read_only": "on",
		"statement_timeout":             "30s",
		"application_name":              "pgmcp",
	} {
		var got string
		if err := p.pool.QueryRow(ctx, "SELECT current_setting($1)", setting).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s = %q, want %q", setting, got, want)
		}
	}
	if _, err := p.pool.Exec(ctx, "CREATE TEMP TABLE pgmcp_ro_probe (i int)"); err == nil {
		t.Error("write succeeded in a read-only session")
	}
}

// TestIntegrationBadPassword verifies that authentication failures are
// classified and do not reveal the password.
//
// Verifies: J-02@1/FR-11, J-02@1/FR-14, J-02@1/AC-05
func TestIntegrationBadPassword(t *testing.T) {
	cfg := integrationConfig(t)
	cfg.Database.Password = "definitely-wrong-sentinel"
	if u, err := url.Parse(os.Getenv("PGMCP_TEST_DSN")); err == nil && u.User != nil {
		if _, ok := u.User.Password(); !ok {
			t.Skip("server may trust this connection without a password")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	p, err := Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	_, err = p.Check(ctx)
	if err == nil {
		t.Skip("server accepted the wrong password (trust authentication)")
	}
	if !errors.Is(err, &Error{Kind: KindAuth}) {
		t.Errorf("err = %v, want authentication error", err)
	}
	if strings.Contains(err.Error(), "definitely-wrong-sentinel") {
		t.Errorf("error leaks password: %v", err)
	}
}
