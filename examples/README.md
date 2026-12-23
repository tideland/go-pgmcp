# Examples

Run from a source checkout after `make dist`. The configuration example
[pgmcp.toml](pgmcp.toml) uses placeholders only:

```sh
PGPASSWORD='<password>' dist/pgmcp --config examples/pgmcp.toml --check
```

Basic invocations:

```sh
dist/pgmcp --help
dist/pgmcp --version
dist/pgmcp --bogus; echo "exit code: $?"   # exit code: 2
```
