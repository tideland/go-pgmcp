# MCP server

`pgmcp --config pgmcp.toml` connects to the configured PostgreSQL database
and, if the health check succeeds, serves the Model Context Protocol over
standard input and output. It runs until the client closes standard input
or the process receives SIGINT or SIGTERM, then closes the connection pool
and exits with `0`. If the database check fails, it exits with `1` before
writing any protocol output.

## Transport

Only **stdio** is supported. In server mode standard output carries
protocol messages only (newline-delimited JSON-RPC); logs go to standard
error. Streamable HTTP and authentication are not available yet.

## Protocol versions

The server uses the official MCP Go SDK and negotiates with the client:

| Version | Notes |
| --- | --- |
| 2026-07-28 | preferred |
| 2025-11-25 | fallback |
| 2025-06-18 | fallback |
| 2025-03-26 | fallback |
| 2024-11-05 | fallback |

Versions 2026-07-28 and 2025-11-25 are covered by automated tests.

## Identity and capabilities

The server identifies itself as `pgmcp` with the application version and
advertises only the `tools` capability. It offers no resources, prompts,
logging or other capabilities.

## Tools

### `server_info`

Reports the pgmcp version and the state of the PostgreSQL connection. It
takes no arguments, runs the database health check on every call, and is
read-only (`readOnlyHint` true, `destructiveHint` false, `idempotentHint`
true, `openWorldHint` false).

Structured result:

| Field | Type | Meaning |
| --- | --- | --- |
| `pgmcp_version` | string | version of pgmcp |
| `postgresql_version` | string | `server_version` of PostgreSQL |
| `postgresql_version_num` | integer | `server_version_num` of PostgreSQL |
| `database` | string | connected database |
| `user` | string | session user |
| `tls` | boolean | whether the connection uses TLS |
| `read_only` | boolean | always `true` |

Host, port, credentials and file paths are never returned.

## Errors

- A failing database check is returned as a tool result with `isError`
  true and a message naming the failure class (`connect`,
  `authentication`, `tls`, `server version`), without credentials.
- Unknown tools and invalid arguments are rejected as produced by the SDK:
  an unknown tool is a protocol error, invalid arguments are reported as an
  `isError` result.

## Cancellation and shutdown

A cancelled request cancels the context of the database operation. On end
of input or SIGINT/SIGTERM outstanding requests are cancelled and the pool
is closed.

## Client configuration example

Most MCP clients start the server as a subprocess. Example with
placeholders only:

```json
{
  "mcpServers": {
    "pgmcp": {
      "command": "/path/to/pgmcp",
      "args": ["--config", "/path/to/pgmcp.toml"],
      "env": { "PGPASSWORD": "<password>" }
    }
  }
}
```
