# Changelog

All notable changes to PgMCP are documented here.

## Unreleased

### Added

- `pgmcp` executable with `--help`, `--version`, defined exit codes and
  signal-aware lifecycle (J-01).
- Documentation and traceability verification tool
  (`development/tools/traceability`, `make traceability`).
- Development knowledge base: manifest, job specification J-01@1,
  ADR-01…06, planning records, templates and `AGENTS.md`.
- Makefile with `check`, `dist` and `dist-all` (binary archives and
  `SHA256SUMS` for darwin, linux and windows on amd64 and arm64).
