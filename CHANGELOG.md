# Changelog

All notable changes to PgMCP are documented here.

## Unreleased

### Added

- Database and schema discovery (J-04): nine read-only tools
  (`list_schemas`, `list_tables`, `list_views`, `describe_table`,
  `list_indexes`, `list_constraints`, `list_functions`, `list_sequences`,
  `list_extensions`) and the resources `pgmcp://schemas`,
  `pgmcp://schemas/{schema}` and `pgmcp://schemas/{schema}/tables/{table}`.
  Only objects accessible to the connected user are shown; lists are
  paginated with cursors; page sizes are set in the new `[discovery]`
  configuration section. The server now advertises `tools` and `resources`.
  ADR-15…18.
- MCP server foundation (J-03): `pgmcp --config FILE` serves MCP over stdio
  using the official Go SDK, negotiating protocol versions 2026-07-28 down
  to 2024-11-05, advertising only the `tools` capability and offering the
  read-only tool `server_info`. Standard output carries protocol messages
  only. ADR-11…14.
- Configuration and PostgreSQL connectivity (J-02): TOML configuration
  (`--config`, `PGMCP_CONFIG`), strict validation, credentials from the
  PostgreSQL environment or `DATABASE_URL`, a `pgx/v5` connection pool with
  TLS, timeouts and read-only sessions, structured logging, and
  `pgmcp --check`. PostgreSQL 16 or newer is required. ADR-07…10.

- `pgmcp` executable with `--help`, `--version`, defined exit codes and
  signal-aware lifecycle (J-01).
- Documentation and traceability verification tool
  (`development/tools/traceability`, `make traceability`).
- Development knowledge base: manifest, job specification J-01@1,
  ADR-01…06, planning records, templates and `AGENTS.md`.
- Makefile with `check`, `dist` and `dist-all` (binary archives and
  `SHA256SUMS` for darwin, linux and windows on amd64 and arm64).
