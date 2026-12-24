// Package config loads and validates the pgmcp configuration.
//
// The configuration consists of a TOML file for non-secret settings and the
// process environment for credentials and optional connection parameters.
// Loading is strict: unknown keys are rejected and all violations are
// reported together.
//
// Implements: J-02@1/FR-01, J-02@1/FR-02, J-02@1/FR-03, J-02@1/FR-04, J-02@1/FR-05
//
// Follows: ADR-08@1, ADR-10@1
package config

import (
	"fmt"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"tideland.dev/go/toml"
)

// Allowed values of enumerated settings.
var (
	// logLevels lists the valid log.level values.
	//
	// Implements: J-02@1/FR-03, J-02@1/FR-12
	//
	// Follows: ADR-10@1
	logLevels = []string{"debug", "info", "warn", "error"}

	// logFormats lists the valid log.format values.
	//
	// Implements: J-02@1/FR-03, J-02@1/FR-12
	//
	// Follows: ADR-10@1
	logFormats = []string{"text", "json"}

	// sslModes lists the valid database.sslmode values.
	//
	// Implements: J-02@1/FR-03, J-02@1/FR-06
	//
	// Follows: ADR-09@1
	sslModes = []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}
)

// Log holds the operational logging settings.
//
// Implements: J-02@1/FR-02, J-02@1/FR-12
//
// Follows: ADR-10@1
type Log struct {
	// Level is one of debug, info, warn and error.
	Level string
	// Format is text or json.
	Format string
}

// Database holds the connection information for the single database.
//
// Implements: J-02@1/FR-02, J-02@1/FR-04, J-02@1/FR-05, J-02@1/FR-06
//
// Follows: ADR-08@1, ADR-09@1, ADR-10@1
type Database struct {
	// Host is a host name, IP address or Unix socket directory; empty
	// selects the driver default.
	Host string
	// Port is the TCP port; zero selects the PostgreSQL default.
	Port int
	// DBName is the database to connect to.
	DBName string
	// User is the PostgreSQL role.
	User string
	// Password is the credential from DATABASE_URL or PGPASSWORD; if empty
	// the driver consults the password file (PGPASSFILE).
	Password Secret
	// SSLMode is the PostgreSQL sslmode.
	SSLMode string
	// SSLRootCert, SSLCert and SSLKey reference certificate files.
	SSLRootCert string
	SSLCert     string
	SSLKey      string
	// ApplicationName is reported to the server.
	ApplicationName string
	// ConnectTimeout bounds connection establishment.
	ConnectTimeout time.Duration
}

// Pool holds the connection pool settings.
//
// Implements: J-02@1/FR-02, J-02@1/FR-07
//
// Follows: ADR-09@1
type Pool struct {
	// MaxConns and MinConns bound the number of connections.
	MaxConns int
	MinConns int
	// MaxConnLifetime is the maximum age of a connection.
	MaxConnLifetime time.Duration
}

// Limits holds the resource limits applied to every session.
//
// Implements: J-02@1/FR-02, J-02@1/FR-08
//
// Follows: ADR-09@1
type Limits struct {
	// StatementTimeout bounds the execution time of a statement.
	StatementTimeout time.Duration
	// IdleInTransactionTimeout bounds idle time inside a transaction.
	IdleInTransactionTimeout time.Duration
}

// Discovery holds the page sizes of the discovery tools and resources.
//
// Implements: J-04@1/FR-04, J-04@1/FR-14
//
// Follows: ADR-17@1
type Discovery struct {
	// DefaultPageSize is used when a request names no limit.
	DefaultPageSize int
	// MaxPageSize is the largest accepted limit.
	MaxPageSize int
}

// maxPageSizeLimit is the largest permitted discovery.max_page_size.
//
// Implements: J-04@1/FR-14, J-04@1/NFR-04
//
// Follows: ADR-17@1
const maxPageSizeLimit = 1000

// Config is the complete validated pgmcp configuration.
//
// Implements: J-02@1/FR-02, J-02@1/FR-05, J-04@1/FR-14
//
// Follows: ADR-08@1, ADR-17@1
type Config struct {
	Log       Log
	Database  Database
	Pool      Pool
	Limits    Limits
	Discovery Discovery
}

// Environment looks up an environment variable; os.Getenv is the
// production implementation.
//
// Implements: J-02@1/FR-04
//
// Follows: ADR-10@1
type Environment func(key string) string

// defaults returns the configuration with all documented defaults.
//
// Implements: J-02@1/FR-02
//
// Follows: ADR-08@1, ADR-09@1
func defaults() Config {
	return Config{
		Log: Log{Level: "info", Format: "text"},
		Database: Database{
			ApplicationName: "pgmcp",
			ConnectTimeout:  10 * time.Second,
		},
		Pool: Pool{MaxConns: 4, MaxConnLifetime: 30 * time.Minute},
		Limits: Limits{
			StatementTimeout:         30 * time.Second,
			IdleInTransactionTimeout: 60 * time.Second,
		},
		Discovery: Discovery{DefaultPageSize: 50, MaxPageSize: 200},
	}
}

// Load reads and validates the configuration file at path. Credentials and
// connection parameters are taken from env; see Parse for the precedence.
//
// Implements: J-02@1/FR-01, J-02@1/FR-02, J-02@1/FR-03
//
// Satisfies: J-02@1/AC-01
//
// Follows: ADR-08@1
func Load(path string, env Environment) (*Config, error) {
	doc, err := toml.Parse(path)
	if err != nil {
		return nil, &Error{File: path, Violations: []Violation{{Message: err.Error()}}}
	}
	return fromDocument(doc, path, env)
}

// Parse validates configuration content given as a string; name is used in
// diagnostics. Precedence from lowest to highest: defaults, PG* environment
// variables, the file, DATABASE_URL.
//
// Implements: J-02@1/FR-02, J-02@1/FR-03, J-02@1/FR-04
//
// Satisfies: J-02@1/AC-01, J-02@1/AC-02, J-02@1/AC-03
//
// Follows: ADR-08@1, ADR-10@1
func Parse(content, name string, env Environment) (*Config, error) {
	doc, err := toml.ParseString(content, name)
	if err != nil {
		return nil, &Error{File: name, Violations: []Violation{{Message: err.Error()}}}
	}
	return fromDocument(doc, name, env)
}

// fromDocument builds the configuration from a parsed document.
//
// Implements: J-02@1/FR-02, J-02@1/FR-03, J-02@1/FR-04, J-02@1/FR-06
//
// Follows: ADR-08@1, ADR-10@1
func fromDocument(doc *toml.Document, name string, env Environment) (*Config, error) {
	if env == nil {
		env = func(string) string { return "" }
	}
	cfg := defaults()
	l := &loader{}

	l.applyEnvironment(&cfg, env)
	for _, k := range doc.Keys() {
		l.add(k, "top-level keys are not supported; use a table")
	}
	for _, s := range doc.Sections() {
		if !slices.Contains([]string{"log", "database", "pool", "limits", "discovery"}, s) {
			l.add(s, "unknown table")
		}
	}

	if sec := l.section(doc, "log", "level", "format"); sec != nil {
		l.str(sec, "log", "level", &cfg.Log.Level)
		l.str(sec, "log", "format", &cfg.Log.Format)
	}
	if sec := l.section(doc, "database", "host", "port", "dbname", "user", "sslmode",
		"sslrootcert", "sslcert", "sslkey", "application_name", "connect_timeout"); sec != nil {
		d := &cfg.Database
		l.str(sec, "database", "host", &d.Host)
		l.integer(sec, "database", "port", &d.Port)
		l.str(sec, "database", "dbname", &d.DBName)
		l.str(sec, "database", "user", &d.User)
		l.str(sec, "database", "sslmode", &d.SSLMode)
		l.str(sec, "database", "sslrootcert", &d.SSLRootCert)
		l.str(sec, "database", "sslcert", &d.SSLCert)
		l.str(sec, "database", "sslkey", &d.SSLKey)
		l.str(sec, "database", "application_name", &d.ApplicationName)
		l.duration(sec, "database", "connect_timeout", &d.ConnectTimeout)
	}
	if sec := l.section(doc, "pool", "max_conns", "min_conns", "max_conn_lifetime"); sec != nil {
		l.integer(sec, "pool", "max_conns", &cfg.Pool.MaxConns)
		l.integer(sec, "pool", "min_conns", &cfg.Pool.MinConns)
		l.duration(sec, "pool", "max_conn_lifetime", &cfg.Pool.MaxConnLifetime)
	}
	if sec := l.section(doc, "limits", "statement_timeout", "idle_in_transaction_session_timeout"); sec != nil {
		l.duration(sec, "limits", "statement_timeout", &cfg.Limits.StatementTimeout)
		l.duration(sec, "limits", "idle_in_transaction_session_timeout", &cfg.Limits.IdleInTransactionTimeout)
	}
	if sec := l.section(doc, "discovery", "default_page_size", "max_page_size"); sec != nil {
		l.integer(sec, "discovery", "default_page_size", &cfg.Discovery.DefaultPageSize)
		l.integer(sec, "discovery", "max_page_size", &cfg.Discovery.MaxPageSize)
	}

	if raw := env("DATABASE_URL"); raw != "" {
		l.applyURL(&cfg.Database, raw)
	}
	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = defaultSSLMode(cfg.Database.Host)
	}
	l.validate(&cfg)

	if len(l.violations) > 0 {
		return nil, &Error{File: name, Violations: l.violations}
	}
	return &cfg, nil
}

// loader accumulates violations while the configuration is read.
//
// Implements: J-02@1/FR-03
//
// Follows: ADR-08@1
type loader struct {
	violations []Violation
}

// add records a violation.
//
// Implements: J-02@1/FR-03
//
// Follows: ADR-08@1
func (l *loader) add(key, format string, args ...any) {
	l.violations = append(l.violations, Violation{Key: key, Message: fmt.Sprintf(format, args...)})
}

// section returns the named table if present and rejects unknown keys and
// nested tables. A password key gets a dedicated message.
//
// Implements: J-02@1/FR-02, J-02@1/FR-04
//
// Satisfies: J-02@1/AC-02, J-02@1/AC-03
//
// Follows: ADR-08@1, ADR-10@1
func (l *loader) section(doc *toml.Document, name string, allowed ...string) *toml.Section {
	if !slices.Contains(doc.Sections(), name) {
		return nil
	}
	sec, err := doc.Section(name)
	if err != nil {
		l.add(name, "%v", err)
		return nil
	}
	for _, k := range sec.Keys() {
		switch {
		case name == "database" && strings.EqualFold(k, "password"):
			l.add(name+"."+k, "passwords must not be stored in the file; use PGPASSWORD, PGPASSFILE or DATABASE_URL")
		case !slices.Contains(allowed, k):
			l.add(name+"."+k, "unknown key")
		}
	}
	for _, s := range sec.Sections() {
		l.add(name+"."+s, "unknown table")
	}
	return sec
}

// str reads a string value if the key is present.
//
// Implements: J-02@1/FR-02
//
// Follows: ADR-08@1
func (l *loader) str(sec *toml.Section, table, key string, dst *string) {
	if !sec.Has(key) {
		return
	}
	v, err := sec.GetString(key)
	if err != nil {
		l.add(table+"."+key, "must be a string")
		return
	}
	*dst = v
}

// integer reads an integer value if the key is present.
//
// Implements: J-02@1/FR-02
//
// Follows: ADR-08@1
func (l *loader) integer(sec *toml.Section, table, key string, dst *int) {
	if !sec.Has(key) {
		return
	}
	v, err := sec.GetInt(key)
	if err != nil {
		l.add(table+"."+key, "must be an integer")
		return
	}
	*dst = int(v)
}

// duration reads a duration string such as "30s" if the key is present.
//
// Implements: J-02@1/FR-02
//
// Follows: ADR-08@1
func (l *loader) duration(sec *toml.Section, table, key string, dst *time.Duration) {
	if !sec.Has(key) {
		return
	}
	s, err := sec.GetString(key)
	if err != nil {
		l.add(table+"."+key, "must be a duration string such as \"30s\"")
		return
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		l.add(table+"."+key, "invalid duration %q (use e.g. \"30s\", \"5m\")", s)
		return
	}
	*dst = d
}

// applyEnvironment sets connection parameters from the standard PostgreSQL
// environment variables; the file overrides them.
//
// Implements: J-02@1/FR-04
//
// Satisfies: J-02@1/AC-03
//
// Follows: ADR-10@1
func (l *loader) applyEnvironment(cfg *Config, env Environment) {
	d := &cfg.Database
	d.Host = env("PGHOST")
	d.DBName = env("PGDATABASE")
	d.User = env("PGUSER")
	d.Password = Secret(env("PGPASSWORD"))
	d.SSLMode = env("PGSSLMODE")
	if p := env("PGPORT"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			l.add("PGPORT", "must be an integer")
		} else {
			d.Port = n
		}
	}
}

// applyURL overrides host, port, database, user, password and, if given,
// the TLS parameters with the values of a postgres:// URL. The URL is never
// included in diagnostics because it may contain a password.
//
// Implements: J-02@1/FR-04, J-02@1/FR-11
//
// Satisfies: J-02@1/AC-03
//
// Follows: ADR-10@1
func (l *loader) applyURL(d *Database, raw string) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		l.add("DATABASE_URL", "must be a valid postgres:// URL")
		return
	}
	if h := u.Hostname(); h != "" {
		d.Host = h
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			l.add("DATABASE_URL", "contains an invalid port")
			return
		}
		d.Port = n
	}
	if name := strings.TrimPrefix(u.Path, "/"); name != "" {
		d.DBName = name
	}
	if u.User != nil {
		if name := u.User.Username(); name != "" {
			d.User = name
		}
		if pw, ok := u.User.Password(); ok {
			d.Password = Secret(pw)
		}
	}
	q := u.Query()
	for param, dst := range map[string]*string{
		"sslmode": &d.SSLMode, "sslrootcert": &d.SSLRootCert,
		"sslcert": &d.SSLCert, "sslkey": &d.SSLKey,
	} {
		if v := q.Get(param); v != "" {
			*dst = v
		}
	}
}

// validate checks ranges, enumerations and required settings.
//
// Implements: J-02@1/FR-03, J-02@1/FR-05
//
// Satisfies: J-02@1/AC-02
//
// Follows: ADR-08@1, ADR-09@1
func (l *loader) validate(cfg *Config) {
	if !slices.Contains(logLevels, cfg.Log.Level) {
		l.add("log.level", "must be one of %s", strings.Join(logLevels, ", "))
	}
	if !slices.Contains(logFormats, cfg.Log.Format) {
		l.add("log.format", "must be one of %s", strings.Join(logFormats, ", "))
	}
	d := cfg.Database
	if d.DBName == "" {
		l.add("database.dbname", "required (file, PGDATABASE or DATABASE_URL)")
	}
	if d.Port < 0 || d.Port > 65535 {
		l.add("database.port", "must be between 0 and 65535")
	}
	if !slices.Contains(sslModes, d.SSLMode) {
		l.add("database.sslmode", "must be one of %s", strings.Join(sslModes, ", "))
	}
	if d.ApplicationName == "" {
		l.add("database.application_name", "must not be empty")
	}
	if d.ConnectTimeout <= 0 {
		l.add("database.connect_timeout", "must be positive")
	}
	if (d.SSLCert == "") != (d.SSLKey == "") {
		l.add("database.sslcert", "sslcert and sslkey must be set together")
	}
	if cfg.Pool.MaxConns < 1 {
		l.add("pool.max_conns", "must be at least 1")
	}
	if cfg.Pool.MinConns < 0 || cfg.Pool.MinConns > cfg.Pool.MaxConns {
		l.add("pool.min_conns", "must be between 0 and max_conns")
	}
	if cfg.Pool.MaxConnLifetime <= 0 {
		l.add("pool.max_conn_lifetime", "must be positive")
	}
	if cfg.Limits.StatementTimeout <= 0 {
		l.add("limits.statement_timeout", "must be positive")
	}
	if cfg.Limits.IdleInTransactionTimeout <= 0 {
		l.add("limits.idle_in_transaction_session_timeout", "must be positive")
	}
	if cfg.Discovery.MaxPageSize < 1 || cfg.Discovery.MaxPageSize > maxPageSizeLimit {
		l.add("discovery.max_page_size", "must be between 1 and %d", maxPageSizeLimit)
	}
	if cfg.Discovery.DefaultPageSize < 1 || cfg.Discovery.DefaultPageSize > cfg.Discovery.MaxPageSize {
		l.add("discovery.default_page_size", "must be between 1 and max_page_size")
	}
}

// defaultSSLMode returns verify-full, relaxed to prefer for local hosts.
//
// Implements: J-02@1/FR-06
//
// Satisfies: J-02@1/AC-04
//
// Follows: ADR-09@1
func defaultSSLMode(host string) string {
	if isLocal(host) {
		return "prefer"
	}
	return "verify-full"
}

// isLocal reports whether host is a Unix socket directory, loopback address
// or localhost. An empty host selects the driver default, which is local.
//
// Implements: J-02@1/FR-06
//
// Follows: ADR-09@1
func isLocal(host string) bool {
	if host == "" || strings.HasPrefix(host, "/") || strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
