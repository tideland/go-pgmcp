# Command-line reference

```text
pgmcp [options]

      --config FILE  TOML configuration file (or PGMCP_CONFIG); starts the server
      --check        verify configuration and database connection, then exit
  -h, --help         print usage and exit
      --version      print the version and exit
```

| Invocation | Output | Exit code |
| --- | --- | --- |
| `pgmcp --help` | usage on stdout | 0 |
| `pgmcp --version` | `pgmcp <version>` on stdout | 0 |
| `pgmcp --config f` | MCP server on stdin/stdout (protocol messages only), log on stderr; runs until input closes or SIGINT/SIGTERM | 0 |
| `pgmcp --config f`, startup check fails | classified error on stderr, nothing on stdout | 1 |
| `pgmcp --config f --check` | redacted server summary on stdout | 0 |
| `pgmcp --config f --check`, database unreachable, authentication or TLS failure, server older than PostgreSQL 16 | classified error on stderr | 1 |
| `pgmcp` without `--config`/`PGMCP_CONFIG`, invalid configuration | diagnostic on stderr | 2 |
| `pgmcp --bogus`, `pgmcp extra` | diagnostic and hint on stderr | 2 |
| runtime failure or cancelled context | error on stderr | 1 |

The version is injected at build time (`make dist`); a plain `go build`
reports `dev`. `--help` and `--version` need neither a configuration, a
PostgreSQL connection nor an MCP client. See
[the configuration reference](configuration.md) and
[the MCP server description](mcp.md).
SIGINT and SIGTERM cancel the application context.
