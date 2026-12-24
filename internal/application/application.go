// Package application implements the pgmcp command-line application:
// argument handling, version reporting, lifecycle and error conventions.
//
// The package is the only place that knows how arguments are interpreted;
// cmd/pgmcp merely wires process-level concerns such as signals and exit
// codes around it.
//
// Implements: J-01@1/FR-01, J-01@1/FR-02, J-01@1/FR-03, J-01@1/FR-05, J-01@1/FR-06,
// J-02@1/FR-01, J-02@1/FR-10, J-02@1/FR-12,
// J-03@1/FR-01, J-03@1/FR-02, J-03@1/FR-09, J-03@1/FR-10, J-03@1/FR-12
//
// Follows: ADR-02@1, ADR-09@1, ADR-10@1, ADR-14@1
package application

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"

	"tideland.dev/go/pgmcp/internal/catalog"
	"tideland.dev/go/pgmcp/internal/config"
	"tideland.dev/go/pgmcp/internal/mcp"
	"tideland.dev/go/pgmcp/internal/postgres"
	"tideland.dev/go/pgmcp/internal/resources"
	"tideland.dev/go/pgmcp/internal/tools"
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
// program name. In server mode stdin carries the protocol requests and
// stdout only protocol responses. Otherwise regular output goes to stdout.
// Operational logs go to stderr; usage and configuration problems are returned as UsageError and
// are not written by Run. env provides environment variables. A cancelled
// ctx makes Run return the context's error. Every resource opened by Run
// is released before it returns.
//
// Implements: J-01@1/FR-01, J-01@1/FR-02, J-01@1/FR-03, J-01@1/FR-05, J-01@1/FR-06, J-01@1/NFR-01,
// J-02@1/FR-01, J-02@1/FR-03, J-02@1/FR-10, J-02@1/FR-12, J-02@1/FR-13, J-02@1/NFR-01,
// J-03@1/FR-01, J-03@1/FR-02, J-03@1/FR-12
//
// Satisfies: J-02@1/AC-01, J-02@1/AC-06, J-03@1/AC-01
//
// Follows: ADR-02@1, ADR-08@1, ADR-09@1, ADR-14@1
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, env config.Environment) error {
	fs := flag.NewFlagSet("pgmcp", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	showVersion := fs.Bool("version", false, "print the version and exit")
	showHelp := fs.Bool("help", false, "print this help and exit")
	fs.BoolVar(showHelp, "h", false, "print this help and exit")
	configPath := fs.String("config", "", "configuration file")
	check := fs.Bool("check", false, "check the configuration and the database connection")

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
	}

	path := *configPath
	if path == "" {
		path = env("PGMCP_CONFIG")
	}
	if path == "" {
		return &UsageError{Err: errors.New("no configuration file: use --config or PGMCP_CONFIG")}
	}
	cfg, err := config.Load(path, env)
	if err != nil {
		return &UsageError{Err: err}
	}
	logger := newLogger(cfg.Log, stderr)
	logger.Info("configuration loaded", "file", path,
		"host", cfg.Database.Host, "dbname", cfg.Database.DBName, "user", cfg.Database.User,
		"sslmode", cfg.Database.SSLMode, "password", cfg.Database.Password)

	if *check {
		return runCheck(ctx, cfg, logger, stdout)
	}
	return runServer(ctx, cfg, logger, stdin, stdout)
}

// runServer opens the pool, runs the health check and serves MCP over
// stdin and stdout until the input ends or ctx is cancelled. A failed
// startup returns before any protocol output. The pool is closed on every
// path.
//
// Implements: J-03@1/FR-01, J-03@1/FR-02, J-03@1/FR-09, J-03@1/FR-10, J-03@1/FR-11, J-03@1/NFR-05, J-04@1/FR-12
//
// Satisfies: J-03@1/AC-01, J-03@1/AC-07
//
// Follows: ADR-14@1, ADR-15@1
func runServer(ctx context.Context, cfg *config.Config, logger *slog.Logger, stdin io.Reader, stdout io.Writer) error {
	pool, err := postgres.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	defer pool.Close()

	provider := poolHealth{pool}
	info, err := provider.Health(ctx)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	logger.Info("server starting", "version", version, "postgresql", info.Version, "transport", "stdio")

	srv := mcp.New(version, logger)
	tools.Register(srv, version, provider, classify)
	cat := catalog.New(pool)
	tools.RegisterDiscovery(srv, cat, tools.PageOptions{Default: cfg.Discovery.DefaultPageSize, Max: cfg.Discovery.MaxPageSize}, classify)
	resources.Register(srv, cat, cfg.Discovery.DefaultPageSize)
	err = srv.RunStdio(ctx, stdin, stdout)
	switch {
	case err == nil, errors.Is(err, io.EOF):
		logger.Info("server stopping", "reason", "input closed")
		return nil
	case ctx.Err() != nil:
		logger.Info("server stopping", "reason", "signal")
		return nil
	default:
		return fmt.Errorf("serve: %w", err)
	}
}

// poolHealth adapts the PostgreSQL pool to the tools.Health interface.
//
// Implements: J-03@1/FR-06, J-03@1/FR-10
//
// Follows: ADR-14@1
type poolHealth struct {
	pool *postgres.Pool
}

// Health runs the pool health check.
//
// Implements: J-03@1/FR-06, J-03@1/FR-10
//
// Follows: ADR-14@1
func (h poolHealth) Health(ctx context.Context) (tools.Info, error) {
	info, err := h.pool.Check(ctx)
	if err != nil {
		return tools.Info{}, err
	}
	return tools.Info{
		Version:    info.Version,
		VersionNum: info.VersionNum,
		Database:   info.Database,
		User:       info.User,
		TLS:        info.TLS,
	}, nil
}

// classify names the failure class of a PostgreSQL error.
//
// Implements: J-03@1/FR-08
//
// Follows: ADR-13@1
func classify(err error) string {
	var pgErr *postgres.Error
	if errors.As(err, &pgErr) {
		return string(pgErr.Kind)
	}
	return ""
}

// runCheck connects to the database, runs the health check, prints a
// redacted summary and releases the pool.
//
// Implements: J-02@1/FR-09, J-02@1/FR-10, J-02@1/FR-11, J-02@1/FR-13, J-02@1/FR-14
//
// Satisfies: J-02@1/AC-06
//
// Follows: ADR-09@1, ADR-10@1
func runCheck(ctx context.Context, cfg *config.Config, logger *slog.Logger, stdout io.Writer) error {
	pool, err := postgres.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("check: %w", err)
	}
	defer pool.Close()

	info, err := pool.Check(ctx)
	if err != nil {
		return fmt.Errorf("check: %w", err)
	}
	logger.Info("database check succeeded", "version", info.Version)
	tlsState := "off"
	if info.TLS {
		tlsState = "on"
	}
	_, err = fmt.Fprintf(stdout, "pgmcp check: ok\nserver: PostgreSQL %s (%d)\ndatabase: %s\nuser: %s\ntls: %s\n",
		info.Version, info.VersionNum, info.Database, info.User, tlsState)
	return wrapWrite(err)
}

// newLogger creates the operational logger writing to w with the level and
// format of cfg.
//
// Implements: J-02@1/FR-12
//
// Satisfies: J-02@1/AC-07
//
// Follows: ADR-10@1
func newLogger(cfg config.Log, w io.Writer) *slog.Logger {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		level = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{Level: level}
	if cfg.Format == "json" {
		return slog.New(slog.NewJSONHandler(w, opts))
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

// usageText is the command-line help text.
//
// Implements: J-01@1/FR-01, J-02@1/FR-01, J-02@1/FR-04, J-02@1/FR-10, J-03@1/FR-12
//
// Follows: ADR-02@1, ADR-14@1
const usageText = `Usage: pgmcp [options]

PgMCP provides controlled access to PostgreSQL through the Model Context
Protocol.

With --config (or PGMCP_CONFIG) pgmcp connects to the database and serves
MCP over standard input and output until input is closed or it receives
SIGINT or SIGTERM. In this mode standard output carries protocol messages
only; logs go to standard error.

Options:
      --config FILE  TOML configuration file (or PGMCP_CONFIG); starts the server
      --check        verify configuration and database connection, then exit
  -h, --help         print this help and exit
      --version      print the version and exit

Credentials are never read from options or the configuration file; use
PGPASSWORD, PGPASSFILE or DATABASE_URL.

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
