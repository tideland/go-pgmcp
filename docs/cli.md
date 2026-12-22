# Command-line reference

```text
pgmcp [options]

  -h, --help     print usage and exit
      --version  print the version and exit
```

| Invocation | Output | Exit code |
| --- | --- | --- |
| `pgmcp --help` | usage on stdout | 0 |
| `pgmcp --version` | `pgmcp <version>` on stdout | 0 |
| `pgmcp` | short notice on stdout | 0 |
| `pgmcp --bogus`, `pgmcp extra` | diagnostic and hint on stderr | 2 |
| runtime failure or cancelled context | error on stderr | 1 |

The version is injected at build time (`make dist`); a plain `go build`
reports `dev`. No PostgreSQL connection or MCP client is needed.
SIGINT and SIGTERM cancel the application context.
