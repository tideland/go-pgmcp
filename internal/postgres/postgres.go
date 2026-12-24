// Package postgres manages the connection to the single configured
// PostgreSQL database: pool configuration, health check and cleanup.
//
// It depends on the pgx driver and on package config only and knows
// nothing about MCP.
//
// Implements: J-02@1/FR-06, J-02@1/FR-07, J-02@1/FR-08, J-02@1/FR-09, J-02@1/FR-13
//
// Follows: ADR-07@1, ADR-09@1
package postgres

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tideland.dev/go/pgmcp/internal/config"
)

// MinServerVersion is the minimum supported PostgreSQL version as
// server_version_num (major version 16).
//
// Implements: J-02@1/FR-09
//
// Follows: ADR-09@1
const MinServerVersion = 160000

// Kind classifies a connectivity failure.
//
// Implements: J-02@1/FR-14
//
// Follows: ADR-09@1
type Kind string

// Failure classes.
const (
	// KindConnect is a network or general connection failure.
	//
	// Implements: J-02@1/FR-14
	//
	// Follows: ADR-09@1
	KindConnect Kind = "connect"

	// KindAuth is an authentication or authorization failure.
	//
	// Implements: J-02@1/FR-14
	//
	// Follows: ADR-09@1
	KindAuth Kind = "authentication"

	// KindTLS is a TLS negotiation or verification failure.
	//
	// Implements: J-02@1/FR-14
	//
	// Follows: ADR-09@1
	KindTLS Kind = "tls"

	// KindTimeout is a statement that exceeded the configured timeout.
	//
	// Implements: J-04@1/FR-10, J-04@1/FR-11
	//
	// Follows: ADR-15@1
	KindTimeout Kind = "timeout"

	// KindVersion is an unsupported server version.
	//
	// Implements: J-02@1/FR-14
	//
	// Follows: ADR-09@1
	KindVersion Kind = "server version"
)

// Error is a classified connectivity failure. Its message never contains
// the password.
//
// Implements: J-02@1/FR-11, J-02@1/FR-14
//
// Follows: ADR-09@1, ADR-10@1
type Error struct {
	// Kind is the failure class.
	Kind Kind
	// Msg is the redacted description.
	Msg string
	// Err is the underlying error.
	Err error
}

// Error returns the classified, redacted message.
//
// Implements: J-02@1/FR-11, J-02@1/FR-14
//
// Follows: ADR-09@1, ADR-10@1
func (e *Error) Error() string {
	return fmt.Sprintf("postgresql %s error: %s", e.Kind, e.Msg)
}

// Unwrap returns the underlying error.
//
// Implements: J-02@1/FR-14
//
// Follows: ADR-09@1
func (e *Error) Unwrap() error {
	return e.Err
}

// Is matches another *Error by its Kind, so errors.Is(err, &Error{Kind: KindAuth})
// classifies failures.
//
// Implements: J-02@1/FR-14
//
// Follows: ADR-09@1
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Msg == "" && t.Kind == e.Kind
}

// classify wraps err with its failure class and removes the password from
// the message.
//
// Implements: J-02@1/FR-11, J-02@1/FR-14
//
// Satisfies: J-02@1/AC-05
//
// Follows: ADR-09@1, ADR-10@1
func classify(err error, password config.Secret) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if pw := password.Reveal(); pw != "" {
		msg = strings.ReplaceAll(msg, pw, "***")
	}
	return &Error{Kind: kindOf(err), Msg: msg, Err: err}
}

// kindOf determines the failure class of err.
//
// Implements: J-02@1/FR-14
//
// Follows: ADR-09@1
func kindOf(err error) Kind {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "57014" {
		return KindTimeout
	}
	if errors.As(err, &pgErr) && (strings.HasPrefix(pgErr.Code, "28") || pgErr.Code == "42501") {
		return KindAuth
	}
	var (
		unknownAuthority x509.UnknownAuthorityError
		hostname         x509.HostnameError
		invalid          x509.CertificateInvalidError
		alert            tls.AlertError
		recordHeader     tls.RecordHeaderError
	)
	if errors.As(err, &unknownAuthority) || errors.As(err, &hostname) || errors.As(err, &invalid) ||
		errors.As(err, &alert) || errors.As(err, &recordHeader) || strings.Contains(err.Error(), "tls error") ||
		strings.Contains(err.Error(), "server refused TLS") {
		return KindTLS
	}
	return KindConnect
}

// PoolConfig derives the pgx pool configuration from cfg without
// connecting: TLS, timeouts, pool limits, application name and the
// read-only session defaults.
//
// Implements: J-02@1/FR-05, J-02@1/FR-06, J-02@1/FR-07, J-02@1/FR-08
//
// Satisfies: J-02@1/AC-04
//
// Follows: ADR-07@1, ADR-09@1, ADR-10@1
func PoolConfig(cfg *config.Config) (*pgxpool.Config, error) {
	d := cfg.Database
	params := [][2]string{{"dbname", d.DBName}, {"sslmode", d.SSLMode}}
	for _, p := range [][2]string{
		{"host", d.Host}, {"user", d.User},
		{"sslrootcert", d.SSLRootCert}, {"sslcert", d.SSLCert}, {"sslkey", d.SSLKey},
	} {
		if p[1] != "" {
			params = append(params, p)
		}
	}
	if d.Port != 0 {
		params = append(params, [2]string{"port", strconv.Itoa(d.Port)})
	}
	pc, err := pgxpool.ParseConfig(keywordString(params))
	if err != nil {
		return nil, classify(fmt.Errorf("invalid connection settings: %w", err), d.Password)
	}
	if d.Password.Set() {
		pc.ConnConfig.Password = d.Password.Reveal()
	}
	pc.ConnConfig.ConnectTimeout = d.ConnectTimeout
	pc.ConnConfig.RuntimeParams["application_name"] = d.ApplicationName
	pc.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	pc.ConnConfig.RuntimeParams["statement_timeout"] = millis(cfg.Limits.StatementTimeout)
	pc.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = millis(cfg.Limits.IdleInTransactionTimeout)

	pc.MaxConns = int32(cfg.Pool.MaxConns)
	pc.MinConns = int32(cfg.Pool.MinConns)
	pc.MaxConnLifetime = cfg.Pool.MaxConnLifetime
	return pc, nil
}

// keywordString formats key/value pairs as a libpq keyword/value string
// with quoting.
//
// Implements: J-02@1/FR-07
//
// Follows: ADR-07@1
func keywordString(params [][2]string) string {
	r := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	parts := make([]string, 0, len(params))
	for _, p := range params {
		parts = append(parts, p[0]+"='"+r.Replace(p[1])+"'")
	}
	return strings.Join(parts, " ")
}

// millis formats d as whole milliseconds for PostgreSQL time settings.
//
// Implements: J-02@1/FR-08
//
// Follows: ADR-09@1
func millis(d time.Duration) string {
	return strconv.FormatInt(d.Milliseconds(), 10)
}

// Info describes the connected server and session.
//
// Implements: J-02@1/FR-09, J-02@1/FR-10
//
// Follows: ADR-09@1
type Info struct {
	// Version is the server_version text, e.g. "16.4".
	Version string
	// VersionNum is server_version_num, e.g. 160004.
	VersionNum int
	// Database and User identify the session.
	Database string
	User     string
	// TLS reports whether the session is encrypted.
	TLS bool
}

// Pool owns the connection pool to the configured database.
//
// Implements: J-02@1/FR-07, J-02@1/FR-13
//
// Follows: ADR-07@1, ADR-09@1
type Pool struct {
	pool     *pgxpool.Pool
	password config.Secret
	timeout  time.Duration
}

// Open creates the pool for cfg. Connections are established lazily; use
// Check to verify connectivity. The caller must Close the pool.
//
// Implements: J-02@1/FR-07, J-02@1/FR-13
//
// Satisfies: J-02@1/AC-05
//
// Follows: ADR-07@1, ADR-09@1
func Open(ctx context.Context, cfg *config.Config) (*Pool, error) {
	pc, err := PoolConfig(cfg)
	if err != nil {
		return nil, err
	}
	p, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, classify(err, cfg.Database.Password)
	}
	return &Pool{pool: p, password: cfg.Database.Password, timeout: cfg.Database.ConnectTimeout}, nil
}

// Close releases all connections. It is safe to call more than once.
//
// Implements: J-02@1/FR-13
//
// Satisfies: J-02@1/AC-05
//
// Follows: ADR-09@1
func (p *Pool) Close() {
	if p != nil && p.pool != nil {
		p.pool.Close()
	}
}

// Check verifies connectivity, reads the server and session information and
// rejects servers below MinServerVersion. It is bounded by the connect
// timeout and the context.
//
// Implements: J-02@1/FR-09, J-02@1/FR-13, J-02@1/FR-14, J-02@1/NFR-05
//
// Satisfies: J-02@1/AC-05
//
// Follows: ADR-09@1
func (p *Pool) Check(ctx context.Context) (Info, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	info, err := check(ctx, p.pool)
	if err != nil {
		var pe *Error
		if errors.As(err, &pe) {
			return Info{}, err
		}
		return Info{}, classify(err, p.password)
	}
	return info, nil
}

// rowQuerier runs a single-row query; *pgxpool.Pool implements it.
//
// Implements: J-02@1/FR-09
//
// Follows: ADR-09@1
type rowQuerier interface {
	// QueryRow executes sql and returns the single result row.
	//
	// Implements: J-02@1/FR-09
	//
	// Follows: ADR-09@1
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// healthQuery verifies the connection and reads server and session facts.
//
// Implements: J-02@1/FR-09, J-02@1/FR-10
//
// Follows: ADR-09@1
const healthQuery = `SELECT 1,
 current_setting('server_version_num')::int,
 current_setting('server_version'),
 current_database(),
 current_user,
 COALESCE((SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()), false)`

// check runs the health query on q and validates the server version.
//
// Implements: J-02@1/FR-09, J-02@1/FR-14
//
// Satisfies: J-02@1/AC-05
//
// Follows: ADR-09@1
func check(ctx context.Context, q rowQuerier) (Info, error) {
	var one int
	var info Info
	err := q.QueryRow(ctx, healthQuery).Scan(&one, &info.VersionNum, &info.Version, &info.Database, &info.User, &info.TLS)
	if err != nil {
		return Info{}, err
	}
	if info.VersionNum < MinServerVersion {
		return Info{}, &Error{
			Kind: KindVersion,
			Msg:  fmt.Sprintf("server %s is older than the supported PostgreSQL %d", info.Version, MinServerVersion/10000),
		}
	}
	return info, nil
}

// ReadOnly runs fn inside a read-only transaction that is always rolled
// back. Failures of the driver are returned as classified errors; a
// cancelled or expired ctx is returned as its context error.
//
// Implements: J-04@1/FR-11
//
// Satisfies: J-04@1/AC-07
//
// Follows: ADR-15@1
func (p *Pool) ReadOnly(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return p.fail(ctx, err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := fn(ctx, tx); err != nil {
		return p.fail(ctx, err)
	}
	return nil
}

// fail maps a driver error to a classified error, except for a finished
// context, whose error is returned as is.
//
// Implements: J-04@1/FR-10, J-04@1/FR-11
//
// Follows: ADR-09@1, ADR-15@1
func (p *Pool) fail(ctx context.Context, err error) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	var pe *Error
	if errors.As(err, &pe) {
		return err
	}
	return classify(err, p.password)
}
