# PgMCP

PgMCP (`pgmcp`) will provide AI models and MCP clients with controlled
access to PostgreSQL databases through the Model Context Protocol.

**Status:** foundation only (job J-01). The executable currently offers
help and version information; PostgreSQL and MCP functionality follow in
later jobs (see [the plan](development/plan/README.md)).

## Installation

PgMCP is distributed as prebuilt binaries, not as source. Download the
archive for your platform (darwin, linux, windows on amd64 or arm64) and
`SHA256SUMS` from the release page, verify and unpack:

```sh
shasum -a 256 -c --ignore-missing SHA256SUMS
tar -xzf pgmcp-<version>-<os>-<arch>.tar.gz
```

## Usage

```sh
pgmcp --help      # usage and exit codes
pgmcp --version   # version information
```

Exit codes: `0` success, `1` runtime failure, `2` usage error. See
[the command-line reference](docs/cli.md) and [examples](examples/README.md).

## Contributing and building from source

Source checkouts are intended for contributors. Requirements: Go 1.27.4,
`make`, `git`.

```sh
make check      # gofmt, vet, race tests, documentation and traceability
make dist       # host binary at dist/pgmcp
make dist-all   # release archives and SHA256SUMS in dist/
```

Development follows a specification-driven workflow documented in
[development/MANIFEST.md](development/MANIFEST.md) and
[docs/development.md](docs/development.md). Agents start with
[AGENTS.md](AGENTS.md).

## License

BSD 3-Clause, see [LICENSE](LICENSE).
