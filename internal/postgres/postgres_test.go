package postgres

import (
	"context"
	"crypto/x509"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tideland.dev/go/pgmcp/internal/config"
)

// testConfig returns a configuration parsed from content.
//
// Verifies: J-02@1/AC-04
func testConfig(t *testing.T, content string, env map[string]string) *config.Config {
	t.Helper()
	cfg, err := config.Parse(content, "t.toml", func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// TestPoolConfig verifies that the pool configuration carries connection
// settings, limits and the read-only session defaults without a database.
//
// Verifies: J-02@1/FR-05, J-02@1/FR-06, J-02@1/FR-07, J-02@1/FR-08, J-02@1/AC-04
func TestPoolConfig(t *testing.T) {
	cfg := testConfig(t, `
[database]
host = "db.example.org"
port = 5433
dbname = "it's"
user = "reader"
application_name = "pgmcp-test"
connect_timeout = "3s"
[pool]
max_conns = 7
min_conns = 1
max_conn_lifetime = "2h"
[limits]
statement_timeout = "5s"
idle_in_transaction_session_timeout = "7s"
`, map[string]string{"PGPASSWORD": "pw-sentinel"})
	pc, err := PoolConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cc := pc.ConnConfig
	if cc.Host != "db.example.org" || cc.Port != 5433 || cc.Database != "it's" || cc.User != "reader" || cc.Password != "pw-sentinel" {
		t.Errorf("connection: %s %d %s %s", cc.Host, cc.Port, cc.Database, cc.User)
	}
	if cc.TLSConfig == nil || cc.TLSConfig.InsecureSkipVerify || cc.TLSConfig.ServerName != "db.example.org" {
		t.Errorf("TLS config for verify-full not strict: %+v", cc.TLSConfig)
	}
	if cc.ConnectTimeout != 3*time.Second || pc.MaxConns != 7 || pc.MinConns != 1 || pc.MaxConnLifetime != 2*time.Hour {
		t.Errorf("limits: %v %d %d %v", cc.ConnectTimeout, pc.MaxConns, pc.MinConns, pc.MaxConnLifetime)
	}
	want := map[string]string{
		"application_name":                    "pgmcp-test",
		"default_transaction_read_only":       "on",
		"statement_timeout":                   "5000",
		"idle_in_transaction_session_timeout": "7000",
	}
	for k, v := range want {
		if got := cc.RuntimeParams[k]; got != v {
			t.Errorf("RuntimeParams[%s] = %q, want %q", k, got, v)
		}
	}
}

// TestPoolConfigLocalTLS verifies the relaxed default for local hosts and
// the disabled mode.
//
// Verifies: J-02@1/FR-06, J-02@1/AC-04
func TestPoolConfigLocalTLS(t *testing.T) {
	pc, err := PoolConfig(testConfig(t, "[database]\nhost = \"127.0.0.1\"\ndbname = \"a\"\n", nil))
	if err != nil {
		t.Fatal(err)
	}
	if pc.ConnConfig.TLSConfig == nil || !pc.ConnConfig.TLSConfig.InsecureSkipVerify {
		t.Errorf("prefer should negotiate TLS without verification: %+v", pc.ConnConfig.TLSConfig)
	}
	pc, err = PoolConfig(testConfig(t, "[database]\nhost = \"db\"\ndbname = \"a\"\nsslmode = \"disable\"\n", nil))
	if err != nil {
		t.Fatal(err)
	}
	if pc.ConnConfig.TLSConfig != nil {
		t.Errorf("disable must not use TLS")
	}
}

// fakeRow is a pgx.Row returning fixed values or an error.
//
// Verifies: J-02@1/AC-05
type fakeRow struct {
	num     int
	version string
	err     error
}

// Scan copies the fixed values into dest.
//
// Verifies: J-02@1/AC-05
func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*dest[0].(*int) = 1
	*dest[1].(*int) = r.num
	*dest[2].(*string) = r.version
	*dest[3].(*string) = "db"
	*dest[4].(*string) = "usr"
	*dest[5].(*bool) = true
	return nil
}

// fakeQuerier returns a fixed fakeRow.
//
// Verifies: J-02@1/AC-05
type fakeQuerier struct{ row fakeRow }

// QueryRow returns the fixed row.
//
// Verifies: J-02@1/AC-05
func (q fakeQuerier) QueryRow(context.Context, string, ...any) pgx.Row { return q.row }

// TestCheck verifies version enforcement and error classification of the
// health check, including password redaction.
//
// Verifies: J-02@1/FR-09, J-02@1/FR-11, J-02@1/FR-14, J-02@1/AC-05
func TestCheck(t *testing.T) {
	info, err := check(context.Background(), fakeQuerier{fakeRow{num: 160004, version: "16.4"}})
	if err != nil || info.Version != "16.4" || info.Database != "db" || !info.TLS {
		t.Fatalf("supported server: %+v, %v", info, err)
	}

	_, err = check(context.Background(), fakeQuerier{fakeRow{num: 150009, version: "15.9"}})
	if !errors.Is(err, &Error{Kind: KindVersion}) {
		t.Errorf("old server err = %v, want version error", err)
	}

	tests := []struct {
		name string
		err  error
		want Kind
	}{
		{"auth", &pgconn.PgError{Code: "28P01", Message: "password authentication failed"}, KindAuth},
		{"tls", x509.UnknownAuthorityError{}, KindTLS},
		{"network", errors.New("dial tcp: connection refused"), KindConnect},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classify(tt.err, "pw-sentinel")
			if !errors.Is(got, &Error{Kind: tt.want}) || !errors.Is(got, tt.err) {
				t.Errorf("classify = %v, want kind %s wrapping the cause", got, tt.want)
			}
		})
	}

	got := classify(errors.New("failed with pw-sentinel in text"), "pw-sentinel")
	if strings.Contains(got.Error(), "pw-sentinel") {
		t.Errorf("error leaks password: %v", got)
	}
}

// TestPoolCloseIdempotent verifies that Close on an opened pool and on a nil
// pool is safe and that Open needs no live server.
//
// Verifies: J-02@1/FR-07, J-02@1/FR-13, J-02@1/AC-05
func TestPoolCloseIdempotent(t *testing.T) {
	p, err := Open(context.Background(), testConfig(t, "[database]\nhost = \"127.0.0.1\"\ndbname = \"a\"\n", nil))
	if err != nil {
		t.Fatal(err)
	}
	p.Close()
	p.Close()
	(*Pool)(nil).Close()
}

// TestCheckUnreachable verifies that an unreachable server yields a
// classified error promptly and honours cancellation.
//
// Verifies: J-02@1/FR-09, J-02@1/FR-13, J-02@1/FR-14, J-02@1/NFR-05, J-02@1/AC-05
func TestCheckUnreachable(t *testing.T) {
	cfg := testConfig(t, "[database]\nhost = \"127.0.0.1\"\nport = 1\ndbname = \"a\"\nsslmode = \"disable\"\nconnect_timeout = \"2s\"\n", nil)
	p, err := Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	start := time.Now()
	_, err = p.Check(context.Background())
	if !errors.Is(err, &Error{Kind: KindConnect}) {
		t.Errorf("err = %v, want connect error", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("check took too long: %v", time.Since(start))
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = p.Check(ctx); err == nil {
		t.Error("cancelled check must fail")
	}
}
