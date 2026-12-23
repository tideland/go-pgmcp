# Development guide

## Workflow

Specification first, implementation after owner agreement, as described
in [the manifest](../development/MANIFEST.md) §6. Jobs live in
[development/jobs](../development/jobs/README.md), decisions in
[development/decisions](../development/decisions/README.md), progress and
traceability matrices in [development/plan](../development/plan/README.md).

## Commands

| Command | Purpose |
| --- | --- |
| `make fmt-check` | gofmt check |
| `make vet` | `go vet` for all modules |
| `make race` | tests with race detector for all modules |
| `make integration` | integration tests, need `PGMCP_TEST_DSN` (see below) |
| `make traceability` | documentation and traceability verification |
| `make check` | all of the above |
| `make dist` | host binary `dist/pgmcp` |
| `make dist-all` | release archives and `dist/SHA256SUMS` |

The Makefile sets `GOWORK=off`; do the same for manual `go` commands in a
surrounding workspace.

## Traceability tool

`development/tools/traceability` is a separate Go module. It checks that
every Go declaration is documented, starts its comment with the identifier
and carries `Implements:`/`Verifies:` (plus `Satisfies:`/`Follows:`)
references that resolve to jobs, requirements, acceptance criteria and
ADRs. It also reports requirement coverage (source references and
planning-matrix evidence), checks required repository paths, ADR sections
and index, and relative Markdown links. Run it with
`make traceability`; violations are printed as
`file:line: [category] declaration: message` and cause a non-zero exit.

## Integration tests

Tests that need PostgreSQL carry the `integration` build tag and are not
part of `make check`. Provide a server of your own (PostgreSQL 16 or newer)
and a `postgres://` URL, for example with a local container:

```sh
docker run -d --name pgmcp-it -e POSTGRES_PASSWORD=<password> -e POSTGRES_DB=pgmcp -p 55432:5432 postgres:16
export PGMCP_TEST_DSN='postgres://postgres:<password>@127.0.0.1:55432/pgmcp'
make integration
```

Without `PGMCP_TEST_DSN` the tests skip.
