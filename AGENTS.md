# AGENTS.md

Instructions for AI development agents and developers working on PgMCP.

1. Read [development/MANIFEST.md](development/MANIFEST.md) first. It defines
   goals, workflow, conventions and decision authority.
2. Read [the plan](development/plan/README.md), the applicable
   [job specification](development/jobs/README.md), the
   [decision index](development/decisions/README.md) and the latest
   [handover](development/handover/README.md).
3. Establish the baseline (branch, HEAD, `git status`) before changing
   anything. Preserve existing owner work.
4. Implement only agreed scope. Do not implement draft jobs. Scope changes
   need a new specification revision.
5. Record architectural decisions as ADRs before implementing them.
6. Every Go declaration (including tests and unexported ones) needs an
   English documentation comment starting with its name, followed by
   `Implements:`, `Satisfies:`, `Follows:` and `Verifies:` paragraphs as
   applicable, using fully qualified identifiers such as `J-01@1/FR-01`
   and `ADR-02@1`. Never invent identifiers.
7. Prefer the Go standard library, then Tideland libraries; other
   dependencies need an ADR ([ADR-06@1](development/decisions/ADR-06@1.md)).
8. Verify with `make check`; never report unexecuted checks as passed.
9. Do not commit or push unless the owner asks. Document runs in
   `development/runs/` and prepare handovers.
10. The owner decides product direction, scope, architecture, dependencies
    and acceptance.

Note: the repository sets `GOWORK=off` in the Makefile; use the same when
running `go` commands manually inside a surrounding Go workspace.
