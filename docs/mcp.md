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
advertises the `tools` and `resources` capabilities, both without
`listChanged` and without subscriptions. It offers no prompts, logging or
other capabilities.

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

## Discovery

The discovery tools describe the structure of the connected database. They
read the PostgreSQL catalogs in read-only transactions, never return table
data, function bodies or owners, and carry the same read-only annotations as
`server_info`.

### Visibility

Only objects the connected database user can access are shown: schemas with
`USAGE`; tables, views and their indexes and constraints with any table
privilege; functions with `EXECUTE`; sequences with `USAGE`, `SELECT` or
`UPDATE`; extensions whose schema is visible. `pg_catalog`,
`information_schema` and `pg_toast` are hidden unless `include_system` is
true. Limitation: a foreign key constraint names the referenced table even
if the user has no privilege on it.

### Tools

| Tool | Arguments | Result |
| --- | --- | --- |
| `list_schemas` | `include_system`, `limit`, `cursor` | page of `name`, `comment` |
| `list_tables` | `schema`, `include_system`, `limit`, `cursor` | page of `schema`, `name`, `kind` (table, partitioned table, foreign table), `comment` |
| `list_views` | like `list_tables` | page of views and materialized views |
| `describe_table` | `schema`, `table` (required) | `schema`, `name`, `kind`, `comment`, `columns` (`name`, `position`, `type`, `not_null`, `default`, `identity`, `generated`, `comment`); works for views |
| `list_indexes` | `schema`, `table` (required), `limit`, `cursor` | page of `name`, `unique`, `primary`, `method`, `columns`, `definition` |
| `list_constraints` | `schema`, `table` (required), `limit`, `cursor` | page of `name`, `type`, `columns`, `referenced_schema`, `referenced_table`, `referenced_columns`, `definition` |
| `list_functions` | `schema`, `include_system`, `limit`, `cursor` | page of `schema`, `name`, `kind`, `arguments`, `result`, `comment` |
| `list_sequences` | `schema`, `include_system`, `limit`, `cursor` | page of `schema`, `name`, `data_type`, `start`, `increment`, `min`, `max`, `cycle`, `comment` |
| `list_extensions` | `include_system`, `limit`, `cursor` | page of `name`, `version`, `schema`, `comment` |

### Pagination

List results are `{"items": [...], "next_cursor": "..."}`; `next_cursor` is
present only if more items exist. Pass it unchanged as `cursor` together
with the same other arguments to get the next page. Ordering is by schema,
name and a tie-breaker, so equal catalog state gives equal output. `limit`
defaults to `discovery.default_page_size` (50) and must not exceed
`discovery.max_page_size` (200, at most 1000); see
[the configuration](configuration.md). A malformed cursor, a cursor of
another call or an out-of-range limit is reported as `invalid arguments`.
`describe_table` is not paginated.

### Resources

| URI | Content (JSON) |
| --- | --- |
| `pgmcp://schemas` | first page of the schemas |
| `pgmcp://schemas/{schema}` | first pages of the tables and views of the schema |
| `pgmcp://schemas/{schema}/tables/{table}` | the description of the table or view with the first pages of its indexes and constraints |

Path segments are percent-encoded. A schema or table that does not exist or
is not accessible is a resource-not-found error. Resources have the default
page size; fetch further pages with the tools. The resource list is static
and never changes.

## Errors

- A failing database call is returned as a tool result with `isError`
  true and a message naming the failure class (`connect`,
  `authentication`, `tls`, `server version`, `timeout`), without
  credentials.
- A missing or inaccessible table or view yields an `isError` result
  starting with `not found`; bad pagination arguments yield one starting
  with `invalid arguments`.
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
