# Development plan

| ID | Title | Status | Dependencies | Spec | ADRs | Evidence | Commit |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [J-01](J-01.md) | Repository foundation and executable application | Review pending | — | [J-01@1](../jobs/J-01@1.md) | ADR-01…06@1 | [J-01-01](../runs/J-01-01.md) | — |
| [J-02](J-02.md) | Configuration and PostgreSQL connectivity | Accepted | J-01 | [J-02@1](../jobs/J-02@1.md) | ADR-07…10@1 | [J-02-01](../runs/J-02-01.md) | — |
| [J-03](J-03.md) | MCP server and protocol foundation | Review pending | J-01, J-02 | [J-03@1](../jobs/J-03@1.md) | ADR-11…14@1 | — | — |
| [J-04](J-04.md) | Database and schema discovery | Review pending | J-02, J-03 | [J-04@1](../jobs/J-04@1.md) | ADR-15…18@1 | [J-04-01](../runs/J-04-01.md) | — |
| J-05 | Controlled read-only SQL execution | Draft | J-04 | — | — | — | — |
| J-06 | PostgreSQL data types and structured results | Draft | J-05 | — | — | — | — |
| J-07 | Access control, policies and operational limits | Draft | J-05 | — | — | — | — |
| J-08 | Controlled data modification and transactions | Draft | J-07 | — | — | — | — |
| J-09 | Integration, deployment and operational readiness | Draft | J-08 | — | — | — | — |

Draft jobs are not adopted; do not implement them implicitly.
