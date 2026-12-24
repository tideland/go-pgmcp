# Configuration reference

`pgmcp` is configured by a TOML file selected with `--config FILE` or the
environment variable `PGMCP_CONFIG` (the option wins). Credentials are never
part of the file. A complete example with placeholders is
[examples/pgmcp.toml](../examples/pgmcp.toml). Unknown tables and keys are
rejected, and all violations are reported together with file and key.
Durations are strings such as `"30s"` or `"5m"`.

## Tables and keys

| Key | Default | Meaning |
| --- | --- | --- |
| `log.level` | `info` | `debug`, `info`, `warn`, `error` |
| `log.format` | `text` | `text` or `json`, written to stderr |
| `database.host` | driver default | host, IP or Unix socket directory |
| `database.port` | `5432` | TCP port |
| `database.dbname` | — (required) | database name |
| `database.user` | driver default | PostgreSQL role |
| `database.sslmode` | see below | `disable`, `allow`, `prefer`, `require`, `verify-ca`, `verify-full` |
| `database.sslrootcert`, `sslcert`, `sslkey` | — | certificate files; `sslcert` and `sslkey` go together |
| `database.application_name` | `pgmcp` | reported to the server |
| `database.connect_timeout` | `10s` | connection establishment |
| `pool.max_conns` | `4` | at least 1 |
| `pool.min_conns` | `0` | at most `max_conns` |
| `pool.max_conn_lifetime` | `30m` | maximum connection age |
| `limits.statement_timeout` | `30s` | applied to every session |
| `limits.idle_in_transaction_session_timeout` | `60s` | applied to every session |
| `discovery.default_page_size` | `50` | items per page if a request names no limit; at most `max_page_size` |
| `discovery.max_page_size` | `200` | largest accepted `limit` of discovery tools; at most 1000 |

`database.sslmode` defaults to `verify-full`, relaxed to `prefer` for Unix
sockets, `localhost` and loopback addresses.

## Credentials and environment

Precedence, lowest to highest: defaults, the PostgreSQL variables `PGHOST`,
`PGPORT`, `PGDATABASE`, `PGUSER`, `PGSSLMODE`, the file, `DATABASE_URL`.

- `PGPASSWORD` provides the password. If none is set, the driver consults the
  password file (`PGPASSFILE` or `~/.pgpass`).
- `DATABASE_URL` (`postgres://user:password@host:port/dbname?sslmode=...`)
  overrides host, port, database, user, password and, if present, the
  `sslmode`, `sslrootcert`, `sslcert` and `sslkey` of the file.
- A `password` key in the file is rejected.
- Passwords and the URL never appear in logs, errors or output (`***`).

## Sessions and limits

Every session is read-only (`default_transaction_read_only=on`) with the
configured statement and idle-in-transaction timeouts. This is a safety
default, not a security boundary: use a dedicated PostgreSQL role with
least privileges. PostgreSQL 16 or newer is required.

## Checking

`pgmcp --config FILE --check` validates the configuration, connects, runs
a health check (`SELECT 1`, server version) and prints server version,
database, user and TLS state. Exit codes: `0` success, `1` connection,
authentication, TLS or version failure, `2` configuration or usage error.
