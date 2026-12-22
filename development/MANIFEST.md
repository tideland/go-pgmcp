# Tideland Go PgMCP — Development Manifest

## 1. Goal

Tideland Go PgMCP is a standalone application providing controlled
access to PostgreSQL databases through the Model Context Protocol
(MCP).

Its purpose is to enable AI models, agents and MCP clients to discover
database structures, retrieve information and perform explicitly
permitted database operations through a consistent, controlled and
documented interface.

The application shall be usable independently of any particular AI
provider, agent framework or development environment.

The executable is named `pgmcp`.

This manifest defines the product vision, development strategy,
architectural principles, documentation conventions, traceability
requirements and development workflow.

It is the primary entry point for developers and AI development agents
joining or continuing the project.

## 2. Guiding principles

- Keep the implementation simple, explicit and maintainable.
- Follow idiomatic Go and established Go project conventions.
- Prefer the Go standard library wherever reasonable.
- Introduce external dependencies only for justified requirements.
- Separate MCP communication, PostgreSQL access and application logic.
- Keep configuration independent of application code.
- Make security and access control explicit architectural concerns.
- Provide deterministic behavior wherever possible.
- Develop incrementally through independently verifiable jobs.
- Make every requirement individually identifiable and traceable.
- Record significant architectural decisions and their rationale.
- Document implementation intent and relevant behavior directly in
  the source code.
- Keep documentation synchronized with implementation.
- Automate verification wherever reasonable.
- Avoid speculative abstractions and premature extensibility.
- Preserve development knowledge independently of individual AI
  sessions and their conversation histories.

## 3. Product vision

PgMCP shall provide a controlled interface between MCP clients and
PostgreSQL databases.

Potential capabilities include:

- Connecting to configured PostgreSQL databases.
- Discovering databases, schemas, tables and views.
- Inspecting columns, data types, constraints and relationships.
- Discovering indexes, functions and stored procedures.
- Inspecting database metadata and statistics.
- Executing permitted SQL statements.
- Returning structured results and meaningful diagnostics.
- Supporting configurable access restrictions.
- Limiting execution time and result sizes.
- Providing transaction support where appropriate.
- Providing operational monitoring and logging.
- Supporting multiple independently configured database connections.
- Supporting different deployment and transport scenarios.

Potential consumers include:

- AI development environments.
- AI agents.
- MCP-enabled applications.
- Database administration tools.
- Data analysis applications.
- Tideland Smalltalk AI.
- Tideland SDAIS.

These capabilities describe the product direction. Their inclusion
in a particular development job requires an explicit specification.

## 4. Architecture

### 4.1 General architecture

The application shall follow a modular architecture with clear
responsibilities and explicit dependencies.

```mermaid
flowchart TD
    Client["MCP Client"]
    Server["MCP Server"]
    Tools["MCP Tools"]
    Policy["Access Control"]
    Database["PostgreSQL Access"]
    PostgreSQL["PostgreSQL"]
    Config["Configuration"]
    Logging["Logging"]

    Client --> Server
    Server --> Tools
    Tools --> Policy
    Policy --> Database
    Database --> PostgreSQL

    Config --> Server
    Config --> Policy
    Config --> Database

    Server --> Logging
    Tools --> Logging
    Database --> Logging
```

The architecture shall allow individual components to be tested
independently.

The MCP implementation, PostgreSQL driver, transport protocols,
configuration format and security model shall be selected through
documented architectural decisions.

No particular library or framework is prescribed by this manifest.

### 4.2 Separation of concerns

The following conceptual responsibilities shall remain distinguishable:

#### Application

- Application initialization.
- Configuration loading.
- Dependency construction.
- Lifecycle management.
- Signal handling.
- Graceful shutdown.

#### MCP

- Protocol initialization.
- Capability negotiation.
- Transport management.
- Tool registration.
- Tool discovery.
- Request and response handling.
- Protocol-specific error handling.

#### Tools

- Definition of available operations.
- Input validation.
- Invocation of application services.
- Result preparation.
- Tool-specific diagnostics.

#### PostgreSQL

- Connection management.
- Connection pooling.
- Database discovery.
- Metadata retrieval.
- Statement execution.
- Transaction management.
- PostgreSQL-specific data conversion.

#### Access control

- Authentication and authorization where applicable.
- Database access restrictions.
- Schema and object restrictions.
- Operation restrictions.
- Execution limits.
- Policy enforcement.

#### Configuration

- Configuration loading.
- Configuration validation.
- Environment integration.
- Credential references.
- Default values.

#### Observability

- Structured logging.
- Operational diagnostics.
- Performance information.
- Audit information where required.

These responsibilities describe architectural boundaries. Their
mapping to Go packages shall follow the requirements and architectural
decisions of the adopted development jobs.

### 4.3 Dependency direction

Dependencies shall remain explicit and understandable.

The application entry point constructs the required components.
Business logic shall remain independent of transport-specific details
wherever practical.

PostgreSQL-specific implementation details shall remain encapsulated
within the responsible packages.

Avoid circular dependencies, unnecessary layers and interfaces without
an identifiable consumer.

## 5. Repository structure

### 5.1 Initial repository structure

The first development job shall establish an idiomatic Go application
repository.

The intended initial structure is:

```text
pgmcp/
├── .gitignore
├── AGENTS.md
├── CHANGELOG.md
├── LICENSE
├── Makefile
├── README.md
├── go.mod
├── go.sum
├── cmd/
│   └── pgmcp/
│       └── main.go
├── internal/
├── docs/
├── examples/
├── development/
│   ├── MANIFEST.md
│   ├── agents/
│   │   └── README.md
│   ├── decisions/
│   │   └── README.md
│   ├── handover/
│   │   └── README.md
│   ├── increments/
│   │   └── README.md
│   ├── jobs/
│   │   └── README.md
│   ├── plan/
│   │   └── README.md
│   ├── queries/
│   │   └── README.md
│   ├── runs/
│   │   └── README.md
│   ├── templates/
│   │   ├── ADR.md
│   │   ├── AGENT.md
│   │   ├── HANDOVER.md
│   │   ├── INCREMENT.md
│   │   ├── JOB.md
│   │   ├── PLAN.md
│   │   ├── QUERY.md
│   │   └── RUN.md
│   └── tools/
│       └── traceability/
└── dist/
```

Create the required directories and initial documentation during
J-01.

Create Go packages within `internal/` as their responsibilities become
part of an adopted job.

Potential packages include:

- `internal/application`
- `internal/config`
- `internal/mcp`
- `internal/tools`
- `internal/postgres`
- `internal/policy`

These package names are initial suggestions. Their final organization
shall be determined by architectural decisions.

### 5.2 Application entry point

Keep `cmd/pgmcp/main.go` focused on application startup, configuration,
dependency construction, lifecycle management and process exit
handling.

The entry point shall remain small and delegate application behavior
to appropriate packages.

The resulting executable shall be named `pgmcp`.

### 5.3 Internal packages

Application-specific packages belong in `internal/`.

Introduce a public `pkg/` directory only when an independently reusable
public Go API becomes an explicit requirement.

Avoid generic package names such as `utils`, `common` or `helpers`
when a more precise responsibility can be identified.

### 5.4 Tests and fixtures

Place Go tests alongside their implementation using `_test.go` files.

Use package-local `testdata/` directories for fixtures.

Introduce separate integration or end-to-end test directories when
their scope requires independent infrastructure or orchestration.

### 5.5 Go modules

The Go module path shall reflect the actual repository location.

Use the current agreed Go version and record it in `go.mod`.

Generate and maintain `go.sum` when dependencies require it.

Review external dependencies before introducing them into the
production dependency graph.

Development tools requiring additional dependencies shall use
independent Go modules where appropriate.

### 5.6 Generated artifacts

Generated executables, temporary files, coverage reports and other
distribution artifacts shall be excluded from version control.

The standard distribution directory is `dist/`.

The standard executable location is `dist/pgmcp`.

### 5.7 License

Preserve an existing repository license.

When no license has been selected, obtain an explicit owner decision
before introducing one.

## 6. Development strategy

### 6.1 Evolutionary development

Development follows an evolutionary, specification-driven approach.

Each development job delivers a coherent, independently verifiable
improvement to the application.

Prefer small, understandable development steps that continuously
produce a working system.

Avoid implementing functionality solely because it might become
useful in a future job.

### 6.2 Development workflow

The preferred workflow is:

1. Inspect the repository and establish the current baseline.
2. Read the applicable development knowledge.
3. Discuss the intended functionality and open questions.
4. Agree on scope, constraints and exclusions.
5. Identify and document relevant architectural decisions.
6. Write the versioned job or increment specification.
7. Assign identifiers to every requirement and constraint.
8. Define numbered acceptance criteria.
9. Establish the initial traceability matrix.
10. Prepare the implementation plan.
11. Implement the agreed functionality.
12. Execute verification and acceptance checks.
13. Complete the traceability matrix.
14. Update product and development documentation.
15. Update the changelog.
16. Record actual verification results and remaining limitations.
17. Prepare the next handover.
18. Submit the changes for owner review.

Implementation shall begin only after the relevant scope has been
agreed upon.

Changes remain uncommitted and unpushed unless the owner explicitly
requests otherwise.

### 6.3 Development states

Use explicit development states.

| State | Meaning |
| --- | --- |
| Draft | Initial idea without an agreed specification |
| Proposed | Prepared for discussion and owner decision |
| Accepted | Scope and relevant decisions have been agreed |
| Planned | Specification and implementation plan are available |
| In progress | Implementation has started |
| Implemented | Agreed functionality has been implemented |
| Verified | Required verification has succeeded |
| Review pending | Submitted for owner review |
| Reviewed | Owner review has been completed |
| Committed | Changes have been committed |
| Published | Changes have been pushed or released |
| Blocked | Further progress requires an unresolved dependency or decision |
| Postponed | Work has been intentionally deferred |
| Superseded | A newer specification or decision replaces this work |
| Cancelled | Work has been explicitly discontinued |

Implementation, verification, review, commit and publication are
separate states.

Never report a state that has not actually been reached.

### 6.4 Baseline verification

Before starting implementation, verify:

- Repository location.
- Current Git branch.
- Current HEAD commit.
- Expected baseline.
- Working tree status.
- Existing staged changes.
- Existing uncommitted changes.
- Existing development preparation.

Preserve unrelated changes and owner work.

Never reset, discard, overwrite or silently replace existing work.

Document relevant differences between the expected and actual
baseline before continuing.

### 6.5 Scope management

Distinguish between:

- Product vision.
- Future ideas.
- Proposed requirements.
- Accepted requirements.
- Implemented functionality.
- Verified functionality.

Illustrative examples do not automatically become requirements.

Material changes to an accepted specification require an explicit
decision and an appropriate specification revision.

## 7. Development knowledge

The `development/` directory contains the persistent development
knowledge of the project.

It shall provide sufficient context for a new developer or AI agent
to understand the product and continue its development without
access to earlier conversations.

### 7.1 Manifest

`development/MANIFEST.md`

Describes the product vision, architectural principles, development
strategy, repository conventions and planning methodology.

Maintain this document when fundamental decisions or development
conventions change.

Keep it understandable independently of individual development jobs.

### 7.2 Planning

`development/plan/`

Contains the current development roadmap and individual planning
records.

Examples:

- `development/plan/README.md`
- `development/plan/J-01.md`
- `development/plan/J-02.md`
- `development/plan/INC-0001.md`

The planning index shall identify:

- Stable identifier.
- Title and intent.
- Current status.
- Dependencies.
- Applicable specification revision.
- Relevant architectural decisions.
- Implementation and verification evidence.
- Commit reference when available.

Every adopted job and increment requires an individual planning
record.

Each planning record shall contain:

- Identification.
- Intent.
- Current status.
- Baseline.
- Dependencies.
- Applicable specification.
- Implementation sequence.
- Applicable decisions.
- Traceability matrix.
- Verification status.
- Known limitations.
- Remaining work.
- Evidence links.
- Commit references when available.

Planning records are maintained throughout the lifecycle of the
corresponding job or increment.

Future ideas remain explicitly identified as drafts.

### 7.3 Jobs

`development/jobs/`

Contains immutable, versioned job specifications.

Examples:

- `development/jobs/J-01@1.md`
- `development/jobs/J-01@2.md`
- `development/jobs/J-02@1.md`

Each job specification shall contain:

1. Identifier and revision.
2. Title.
3. Date.
4. Goal and motivation.
5. Baseline and dependencies.
6. Functional requirements.
7. Non-functional requirements.
8. Constraints.
9. Explicit exclusions.
10. Architectural references.
11. Numbered acceptance criteria.
12. Documentation requirements.
13. Verification requirements.
14. Open questions where applicable.

Every requirement and constraint shall have an individual identifier.

Every acceptance criterion shall explicitly reference the requirements
and constraints it verifies.

An adopted specification shall be preserved.

Material scope changes require a new revision.

### 7.4 Increments

`development/increments/`

Contains smaller, independently specified changes outside the regular
job sequence.

Examples:

- `development/increments/INC-0001@1.md`
- `development/increments/INC-0002@1.md`

Increments may address:

- Defects.
- Small enhancements.
- Operational improvements.
- Additional tests.
- Documentation corrections.
- Focused architectural changes.
- Dependency updates.
- Technical debt.
- Performance improvements.
- Security improvements.

Each increment follows the same requirements identification,
traceability, architectural decision and verification principles as
a regular job.

An increment may refer to an existing job without modifying its
historical specification.

### 7.5 Architectural decisions

`development/decisions/`

Create and maintain versioned Architecture Decision Records (ADRs)
throughout the development of the application.

Architectural decisions shall be recorded before implementing the
affected functionality.

Every significant architectural decision requires an ADR.

This includes decisions concerning:

- Repository and module structure.
- Application architecture.
- Package responsibilities and boundaries.
- External dependencies.
- PostgreSQL driver selection.
- Connection and transaction management.
- MCP implementation and protocol versions.
- Transport protocols.
- Configuration management.
- Authentication and authorization.
- Security and access restrictions.
- Error handling and diagnostics.
- Logging and observability.
- Concurrency and resource ownership.
- Data representation and conversion.
- Testing strategy.
- Build and distribution strategy.
- Development workflow.
- Source documentation and traceability.

Use stable, sequential identifiers and explicit revisions.

Examples:

- `development/decisions/ADR-01@1.md`
- `development/decisions/ADR-02@1.md`
- `development/decisions/ADR-02@2.md`

Each ADR shall contain the following sections:

1. Identifier and revision.
2. Title.
3. Date.
4. Status.
5. Context.
6. Relevant requirements and constraints.
7. Considered alternatives.
8. Decision.
9. Rationale.
10. Positive and negative consequences.
11. Implementation implications.
12. Related jobs, increments and decisions.
13. Superseded decisions, where applicable.

Supported states include:

- Proposed.
- Accepted.
- Rejected.
- Superseded.
- Deprecated.

An ADR shall explain why a decision was made, including the relevant
trade-offs and rejected alternatives.

Keep accepted ADR revisions immutable.

Create a new revision or a superseding ADR when a decision changes.

Maintain `development/decisions/README.md` as the decision index,
including identifiers, titles, status and relationships between
decisions.

Every job and increment shall identify its applicable ADRs and
determine whether additional architectural decisions are required.

Explicitly record when a job or increment introduces no new
architectural decisions.

The initial architectural decisions shall be prepared during J-01.

### 7.6 Agents

`development/agents/`

Contains versioned instructions for specialized development agents.

Examples:

- `development/agents/architect@1.md`
- `development/agents/requirements-engineer@1.md`
- `development/agents/go-engineer@1.md`
- `development/agents/postgresql-engineer@1.md`
- `development/agents/mcp-engineer@1.md`
- `development/agents/test-engineer@1.md`
- `development/agents/security-reviewer@1.md`
- `development/agents/documentation-engineer@1.md`
- `development/agents/reviewer@1.md`

Agent instructions shall define:

- Identifier and revision.
- Purpose.
- Responsibilities.
- Required inputs.
- Expected outputs.
- Constraints.
- Applicable architectural decisions.
- Documentation obligations.
- Traceability obligations.
- Verification obligations.
- Collaboration boundaries.

Use specialized agents when they provide a meaningful benefit.

Parallel agents shall have clearly separated responsibilities and
explicitly defined ownership of their work.

The coordinating agent remains responsible for integration,
consistency, conflict resolution and final verification.

Maintain `development/agents/README.md` as the agent index.

### 7.7 Queries

`development/queries/`

Contains relevant development requests, implementation prompts and
other reproducible instructions.

Examples:

- `development/queries/J-01@1.md`
- `development/queries/J-02@1.md`
- `development/queries/INC-0001@1.md`

Preserve original requests separately from derived specifications,
architectural decisions and implementation results.

Record references to the associated jobs, increments and decisions.

Queries describing historical work shall remain immutable.

### 7.8 Handovers

`development/handover/`

Contains instructions for continuing development in a subsequent
session.

Examples:

- `development/handover/J-01.md`
- `development/handover/J-02.md`
- `development/handover/J-02-implementation.md`

Each handover shall identify:

- Current baseline.
- Existing uncommitted changes.
- Required reading.
- Agreed scope.
- Applicable specifications.
- Relevant requirements.
- Open questions.
- Relevant architectural decisions.
- Known limitations.
- Expected next steps.
- Verification requirements.
- Suggested next-session prompt.

A handover shall be sufficiently detailed to allow another developer
or AI agent to continue development without previous conversation
history.

### 7.9 Run records

`development/runs/`

Contains implementation and verification evidence.

Examples:

- `development/runs/J-01-01.md`
- `development/runs/J-01-02.md`
- `development/runs/INC-0001-01.md`

Each run record shall contain:

- Execution date.
- Git branch and baseline.
- Initial working tree status.
- Specification revision.
- Applicable architectural decisions.
- Participating agents where relevant.
- Implemented changes.
- Requirements addressed.
- Acceptance criteria covered.
- Executed commands.
- Actual verification results.
- Failed or skipped checks.
- Known limitations.
- Remaining work.
- Final working tree status.

Never report an unexecuted check as successful.

Preserve historical run records. Record later verification and
corrections as additional evidence.

### 7.10 Templates

`development/templates/`

Contains reusable templates for development documents.

Provide templates for:

- Job specifications.
- Increment specifications.
- Architectural decision records.
- Planning records.
- Traceability matrices.
- Agent instructions.
- Development queries.
- Handovers.
- Run records.

Templates shall follow the conventions defined in this manifest.

### 7.11 Development tools

`development/tools/`

Contains tools supporting development, verification and maintenance.

Examples include:

- Documentation verification.
- Requirement traceability verification.
- Architecture consistency checks.
- Development reports.
- Test fixture generation.

Keep development tools independent of the production application
wherever practical.

Tools requiring independent dependencies shall use isolated Go
modules.

### 7.12 Historical preservation

Preserve historical:

- Specifications.
- Requirements.
- Architectural decisions.
- Development queries.
- Agent instructions.
- Run records.
- Verification evidence.

Do not retroactively rewrite historical decisions to match the
current implementation.

Identify superseded decisions explicitly and provide references to
their replacements.

## 8. Requirements and traceability

### 8.1 General requirements

Every requirement in a development job or increment shall have a
unique, stable identifier.

Requirements shall be individually identifiable, understandable,
implementable and verifiable.

This includes requirements concerning:

- Functional behavior.
- Non-functional behavior.
- Architecture.
- Security.
- Performance.
- Operations.
- Documentation.
- Testing.
- Build and distribution.
- Development tooling.

A requirement shall describe one independently understandable
responsibility or behavior.

Avoid combining unrelated requirements under a single identifier.

### 8.2 Requirement identifiers

Use the following identifier conventions:

| Prefix | Meaning |
| --- | --- |
| FR | Functional requirement |
| NFR | Non-functional requirement |
| CON | Constraint |
| AC | Acceptance criterion |
| ADR | Architectural decision record |

Identifiers are numbered sequentially within their respective
specification and category.

Examples:

- `J-01@1/FR-01`
- `J-01@1/FR-02`
- `J-01@1/NFR-01`
- `J-01@1/CON-01`
- `J-01@1/AC-01`
- `INC-0001@1/FR-01`
- `INC-0001@1/NFR-01`
- `INC-0001@1/CON-01`
- `INC-0001@1/AC-01`
- `ADR-01@1`

References outside the containing specification shall identify the
applicable specification revision.

Within a specification, abbreviated identifiers may be used when
their meaning is unambiguous.

Never reuse an identifier for a different requirement.

When revising a specification, preserve existing identifiers wherever
their meaning remains unchanged.

Explicitly identify removed, superseded or replaced requirements.

### 8.3 Requirement classification

#### Functional requirements

Functional requirements describe observable capabilities and
behavior of the application or its development tools.

#### Non-functional requirements

Non-functional requirements describe quality attributes and
operational characteristics.

Examples include:

- Reliability.
- Performance.
- Maintainability.
- Security.
- Resource consumption.
- Testability.
- Portability.
- Observability.

#### Constraints

Constraints define mandatory boundaries and restrictions.

Examples include:

- Programming language.
- Supported platforms.
- Required executable name.
- Dependency restrictions.
- Compatibility requirements.
- Architectural restrictions.

### 8.4 Requirement specification

Each requirement shall have:

- Identifier.
- Short title.
- Clear description.
- Relevant rationale where necessary.
- Dependencies where applicable.
- Applicable architectural decisions.

Example:

#### FR-01 — Command-line help

The application shall display its supported command-line options
when invoked with `--help`.

#### FR-02 — Version information

The application shall display its version when invoked with
`--version`.

#### NFR-01 — Startup independence

Displaying help or version information shall not require a
PostgreSQL connection or an available MCP client.

#### CON-01 — Executable name

The application executable shall be named `pgmcp`.

These examples illustrate the required specification format.

### 8.5 Acceptance criteria

Every acceptance criterion shall have a stable identifier and
explicitly reference the requirements it verifies.

Acceptance criteria shall be:

- Clear.
- Independently understandable.
- Observable.
- Verifiable.
- Reproducible.
- Traceable.

Where appropriate, describe acceptance criteria using the
Given-When-Then structure.

Example:

#### AC-01 — Display command-line help

Requirements: `FR-01`, `NFR-01`, `CON-01`.

**Given**

An installed PgMCP executable without a configured PostgreSQL
connection.

**When**

The user invokes `pgmcp --help`.

**Then**

The executable displays its supported command-line options and
terminates successfully.

**Verification**

Automated command-line integration test.

Every requirement and constraint shall be covered by at least one
acceptance criterion or an explicitly documented verification
procedure.

Distinguish automated verification from manual acceptance and
environment-dependent integration checks.

### 8.6 Traceability chain

Maintain bidirectional traceability between:

- Original development requests.
- Functional requirements.
- Non-functional requirements.
- Constraints.
- Architectural decisions.
- Acceptance criteria.
- Source code.
- Automated tests.
- Verification evidence.

```mermaid
flowchart TD
    Query["Development Request"]
    Specification["Job or Increment"]
    Requirements["Requirements and Constraints"]
    Decisions["Architectural Decisions"]
    Acceptance["Acceptance Criteria"]
    Implementation["Source Code"]
    Tests["Automated Tests"]
    Evidence["Verification Evidence"]
    Matrix["Traceability Matrix"]

    Query --> Specification
    Specification --> Requirements
    Requirements --> Decisions
    Requirements --> Acceptance
    Requirements --> Implementation
    Decisions --> Implementation
    Acceptance --> Tests
    Implementation --> Tests
    Tests --> Evidence
    Requirements --> Matrix
    Decisions --> Matrix
    Implementation --> Matrix
    Evidence --> Matrix
```

A developer shall be able to determine why a particular implementation
exists and which requirements would be affected by changing it.

A developer shall also be able to locate the implementation and
verification of a particular requirement.

### 8.7 Traceability matrix

Each adopted job and increment shall maintain a traceability matrix
in its corresponding planning record.

The matrix shall identify:

- Requirement or constraint.
- Applicable architectural decisions.
- Acceptance criteria.
- Implementation locations.
- Relevant tests.
- Verification evidence.
- Current verification status.

Example:

| Requirement | Decision | Acceptance | Implementation | Verification |
| --- | --- | --- | --- | --- |
| FR-01 | ADR-01@1 | AC-01 | cmd/pgmcp/main.go | TestCommandHelp |
| FR-02 | ADR-01@1 | AC-02 | internal/application/version.go | TestVersion |
| NFR-01 | ADR-01@1 | AC-01, AC-02 | internal/application/ | Integration test |
| CON-01 | ADR-01@1 | AC-03 | Makefile | Distribution check |

The matrix shall be updated whenever requirements, implementation
locations or verification procedures change.

Use relative Markdown links to referenced documents and source files
wherever practical.

The matrix shall distinguish between implemented requirements and
successfully verified requirements.

### 8.8 Change impact analysis

Before modifying an existing implementation, identify:

- Current requirement references.
- Applicable architectural decisions.
- Relevant acceptance criteria.
- Existing automated tests.
- Dependent components.
- Documentation affected by the change.

Determine whether the modification requires:

- An existing requirement to be revised.
- A new requirement.
- A new increment.
- A new architectural decision.
- Additional acceptance criteria.
- Updated verification evidence.

Retain valid historical references and add references for subsequent
changes that materially affect the implementation.

### 8.9 Traceability integrity

All traceability references shall resolve to existing development
documents and identifiers.

Never fabricate identifiers.

Never associate implementation or tests with unrelated requirements
merely to satisfy automated verification.

References to future requirements shall remain in planning documents
until the corresponding specification has been adopted.

All examples in this section are illustrative and do not constitute
adopted requirements.

## 9. Go implementation conventions

### 9.1 General conventions

Use the current agreed Go version and idiomatic Go conventions.

- Use standard Go project and package organization.
- Keep packages cohesive and dependencies explicit.
- Prefer small, focused functions.
- Define interfaces where they are consumed.
- Avoid unnecessary abstraction layers.
- Follow standard Go naming conventions.
- Use `context.Context` for cancellable operations.
- Propagate errors with meaningful context.
- Support graceful application shutdown.
- Avoid mutable global state.
- Keep concurrency ownership explicit.
- Make resource ownership and cleanup responsibilities clear.
- Keep dependencies minimal and justified.
- Use `gofmt` for formatting.

### 9.2 Source documentation and traceability

Write all source code comments in English.

Every declared type, function, method, package-level variable and
package-level constant shall have a human-readable documentation
comment immediately preceding its declaration.

This requirement applies regardless of whether the declaration is
exported or unexported.

It applies to:

- Production code.
- Internal packages.
- Command-line applications.
- Test code.
- Test fixtures written in Go.
- Benchmarks.
- Executable examples.
- Development tools.
- Supporting applications.

Documentation is part of the implementation and shall be maintained
with the same care as executable code.

#### Documentation purpose

Documentation comments shall help future developers understand:

- Why the declaration exists.
- Which responsibility it implements.
- How it is intended to be used.
- Which assumptions and invariants apply.
- Which dependencies and architectural decisions affect it.
- Which side effects and failure conditions are relevant.
- Which concurrency guarantees apply.
- Which resources it owns or releases.
- Which considerations apply when extending or modifying it.

Include information relevant to the particular declaration.

Explain relevant behavior and design intent in complete sentences.

Avoid comments that merely repeat the declaration name, signature,
parameter list or implementation.

Start each documentation comment with the declared Go identifier,
following Go documentation conventions.

#### Mandatory documentation coverage

| Declaration | Documentation | Traceability |
| --- | --- | --- |
| Exported type | Mandatory | Mandatory |
| Unexported type | Mandatory | Mandatory |
| Type alias | Mandatory | Mandatory |
| Interface | Mandatory | Mandatory |
| Interface method | Mandatory | Mandatory |
| Exported function | Mandatory | Mandatory |
| Unexported function | Mandatory | Mandatory |
| Exported method | Mandatory | Mandatory |
| Unexported method | Mandatory | Mandatory |
| Package-level variable | Mandatory | Mandatory |
| Package-level constant | Mandatory | Mandatory |
| Initialization function | Mandatory | Mandatory |
| Main function | Mandatory | Mandatory |
| Test function | Mandatory | Mandatory |
| Test helper | Mandatory | Mandatory |
| Benchmark | Mandatory | Mandatory |
| Executable example | Mandatory | Mandatory |

Document struct fields whenever their purpose, ownership, lifecycle,
constraints or usage require explanation.

Document local variables, local constants, anonymous functions and
individual implementation steps when their purpose or behavior
requires additional explanation.

#### Traceability paragraphs

Following the human-readable description, include a blank comment
line and the applicable traceability paragraphs.

Use the following keywords:

- `Implements:` identifies applicable requirements and constraints.
- `Satisfies:` identifies applicable acceptance criteria.
- `Follows:` identifies applicable architectural decisions.
- `Verifies:` identifies requirements and acceptance criteria
  verified by tests and executable examples.

Every maintained production declaration shall have at least one
applicable requirement or constraint reference.

Every test and executable example shall identify the requirements
or acceptance criteria it actually verifies.

Include architectural decision references whenever the declaration
implements or depends on a documented architectural decision.

Shared infrastructure may reference multiple requirements.

Never fabricate identifiers or associate declarations with unrelated
requirements merely to satisfy documentation checks.

#### Type example

```go
// Server coordinates the lifecycle of the MCP server and its
// registered tools.
//
// A Server owns its transport and releases all associated resources
// when Run terminates. Its configuration remains immutable throughout
// its lifetime.
//
// Implements: J-03@1/FR-01, J-03@1/NFR-02.
// Satisfies: J-03@1/AC-01, J-03@1/AC-04.
// Follows: ADR-04@1.
type Server struct {
    // ...
}
```

#### Unexported type example

```go
// connectionState retains the operational state of one PostgreSQL
// connection.
//
// Access is restricted to the connection manager. Callers receive
// detached status information to prevent concurrent modification.
//
// Implements: J-02@1/FR-03, J-02@1/NFR-02.
// Follows: ADR-03@1.
type connectionState struct {
    // ...
}
```

#### Interface example

```go
// Executor defines the database operations required by MCP tools.
//
// Implementations shall respect context cancellation and enforce
// the configured execution limits.
//
// Implements: J-05@1/FR-01, J-05@1/NFR-03.
// Follows: ADR-05@1.
type Executor interface {
    // Execute runs a permitted statement and returns its structured
    // result. Cancellation terminates the underlying operation.
    //
    // Implements: J-05@1/FR-01, J-05@1/NFR-03.
    // Satisfies: J-05@1/AC-01.
    Execute(ctx context.Context, statement string) (Result, error)
}
```

#### Function example

```go
// newServer creates a server using the supplied configuration.
//
// Construction validates the configuration without establishing
// database connections or starting background goroutines.
//
// Implements: J-03@1/FR-01, J-03@1/NFR-01.
// Satisfies: J-03@1/AC-01.
// Follows: ADR-04@1.
func newServer(cfg Config) (*Server, error) {
    // ...
}
```

#### Method example

```go
// Run starts the configured transport and processes incoming MCP
// requests until the supplied context is cancelled.
//
// Cancellation stops accepting new requests and initiates an orderly
// shutdown of active operations.
//
// Implements: J-03@1/FR-02, J-03@1/NFR-02.
// Satisfies: J-03@1/AC-02, J-03@1/AC-04.
// Follows: ADR-04@1.
func (s *Server) Run(ctx context.Context) error {
    // ...
}
```

#### Unexported method example

```go
// releaseConnection returns a previously acquired connection to
// its pool after completing or cancelling an operation.
//
// The caller shall invoke this method exactly once for each
// successfully acquired connection.
//
// Implements: J-02@1/FR-03, J-02@1/NFR-02.
// Satisfies: J-02@1/AC-05.
// Follows: ADR-03@1.
func (m *Manager) releaseConnection(conn *Connection) {
    // ...
}
```

#### Global constant example

```go
// defaultQueryTimeout limits the execution time of database queries
// when no explicit timeout has been configured.
//
// The default prevents long-running statements from indefinitely
// occupying connections in the database pool.
//
// Implements: J-05@1/NFR-03.
// Satisfies: J-05@1/AC-07.
// Follows: ADR-06@1.
const defaultQueryTimeout = 30 * time.Second
```

#### Global variable example

```go
// ErrAccessDenied identifies operations rejected by the configured
// access policy.
//
// Callers may use errors.Is to distinguish policy violations from
// PostgreSQL errors without depending on diagnostic text.
//
// Implements: J-07@1/FR-03.
// Satisfies: J-07@1/AC-05.
// Follows: ADR-08@1.
var ErrAccessDenied = errors.New("access denied")
```

#### Grouped declarations

Every named declaration inside a grouped constant, variable or type
declaration shall have its own documentation and traceability
references.

A group-level comment may additionally explain their common purpose.

```go
const (
    // defaultPort defines the PostgreSQL connection port used when
    // the configuration omits an explicit port.
    //
    // Implements: J-02@1/FR-01.
    // Follows: ADR-02@1.
    defaultPort = 5432

    // defaultPoolSize limits the initial number of concurrently
    // available database connections.
    //
    // Implements: J-02@1/NFR-02.
    // Follows: ADR-03@1.
    defaultPoolSize = 10
)
```

Prefer one declared identifier per declaration when individual
documentation would otherwise become ambiguous.

#### Test example

```go
// TestServerCancellation verifies that cancelling the execution
// context terminates the server and releases its resources.
//
// Verifies: J-03@1/NFR-02, J-03@1/AC-04.
// Follows: ADR-04@1.
func TestServerCancellation(t *testing.T) {
    // ...
}
```

#### Test helper example

```go
// newTestServer creates an isolated server with a deterministic
// transport and registers cleanup with the current test.
//
// Implements: J-03@1/FR-01.
// Follows: ADR-04@1.
func newTestServer(t *testing.T) *Server {
    // ...
}
```

Test helpers, fixtures and supporting declarations shall document
their purpose and reference the requirements or acceptance criteria
they support.

#### Declarations affected by multiple specifications

When a declaration is extended by a later job or increment, retain
applicable original references and add the new references.

```go
// Execute runs a permitted SQL statement and returns the resulting
// rows together with their PostgreSQL column metadata.
//
// Execution respects the configured timeout, row limit and access
// policy. Cancellation propagates to the database driver.
//
// Implements: J-05@1/FR-01, J-05@1/NFR-03, J-07@1/FR-03,
// INC-0002@1/FR-01.
// Satisfies: J-05@1/AC-01, J-07@1/AC-05, INC-0002@1/AC-02.
// Follows: ADR-05@1, ADR-08@1.
func (e *Executor) Execute(
    ctx context.Context,
    statement string,
) (Result, error) {
    // ...
}
```

#### Package documentation

Document package responsibilities using package comments,
preferably in `doc.go`.

Package documentation should explain:

- Purpose.
- Responsibilities.
- Architectural position.
- Dependencies.
- Important abstractions.
- Resource ownership.
- Relevant architectural decisions.

#### Inline documentation

Use inline comments to explain:

- Non-obvious algorithms.
- Technical limitations.
- Concurrency considerations.
- PostgreSQL-specific behavior.
- Protocol-specific behavior.
- Deliberately chosen implementation details.
- Important security considerations.
- Reasons for deviations from common conventions.

Avoid redundant comments describing obvious implementation steps.

#### Documentation maintenance

Update documentation and traceability whenever behavior,
responsibilities, requirements or architectural decisions change.

Remove obsolete references and preserve applicable historical
references.

All identifiers in the examples above are illustrative. Actual
implementation references shall resolve to adopted specifications
and architectural decisions.

### 9.3 Automated documentation and traceability verification

Provide an automated verification tool using the Go parser and
abstract syntax tree facilities.

The tool shall inspect all maintained Go source and test files and
verify:

- Documentation of exported and unexported types.
- Documentation of type aliases.
- Documentation of interface methods.
- Documentation of exported and unexported functions.
- Documentation of exported and unexported methods.
- Documentation of package-level variables.
- Documentation of package-level constants.
- Individual documentation of grouped declarations.
- Documentation comments beginning with the declared identifier.
- Presence of applicable traceability paragraphs.
- Validity of referenced jobs and increments.
- Validity of referenced specification revisions.
- Validity of referenced requirement identifiers.
- Validity of referenced acceptance criteria.
- Validity of referenced architectural decisions.
- Coverage of adopted requirements by implementation or documented
  verification evidence.
- Existence of referenced source files and test declarations.

Report violations with:

- Source filename.
- Line number.
- Declaration name.
- Violation category.
- Meaningful diagnostic.
- Invalid reference where applicable.

The verification tool shall return a nonzero exit status when
mandatory checks fail.

Provide the Makefile target:

```sh
make traceability
```

Include this verification in:

```sh
make check
```

The verification tool shall itself comply with all applicable
documentation and traceability requirements.

Keep development verification tools independent of the production
application's dependency graph.

Generated source files and third-party dependencies may be excluded
when explicitly identified and documented.

Human review remains responsible for the semantic quality and
accuracy of documentation and traceability references.

### 9.4 Error handling

Follow idiomatic Go error handling.

- Return errors explicitly.
- Preserve underlying errors where useful.
- Use error wrapping to provide meaningful context.
- Support `errors.Is` and `errors.As` where appropriate.
- Distinguish configuration, transport, protocol, policy and database
  errors.
- Avoid exposing credentials or confidential connection details.
- Avoid panics for expected operational failures.
- Define the responsibility for logging and returning errors.

Error messages shall help both human operators and MCP clients
understand and resolve failures.

### 9.5 Concurrency and lifecycle

Every goroutine shall have:

- An identifiable owner.
- A defined purpose.
- A termination condition.
- Appropriate cancellation behavior.
- A defined cleanup strategy.

Document concurrency guarantees and synchronization requirements.

Avoid goroutine leaks, unbounded queues and uncontrolled resource
allocation.

Prefer explicit lifecycle management over implicit background
activity.

### 9.6 Dependency management

Before adding an external dependency, evaluate:

- Functional suitability.
- Maintenance activity.
- API stability.
- License compatibility.
- Security implications.
- Transitive dependencies.
- Testing support.
- Long-term maintainability.
- Availability of standard library alternatives.

Record significant dependency decisions in an ADR.

Avoid introducing production dependencies solely for development
or testing convenience.

### 9.7 Implementation quality

Prefer:

- Explicit behavior.
- Small and cohesive components.
- Meaningful identifiers.
- Clear ownership.
- Predictable resource consumption.
- Straightforward control flow.
- Testable boundaries.
- Consistent error propagation.

Consider future maintenance and extension when choosing between
otherwise equivalent implementations.

## 10. PostgreSQL principles

### 10.1 General requirements

PostgreSQL access shall be implemented using a maintained,
well-established Go driver.

Architectural decisions shall address:

- Connection establishment.
- Connection pooling.
- Authentication and TLS.
- Database and schema selection.
- PostgreSQL data type mapping.
- Parameterized statements.
- Transaction boundaries.
- Query cancellation and timeouts.
- Row and result-size limits.
- Error handling.
- Resource cleanup.
- Supported PostgreSQL versions.

### 10.2 Data representation

Preserve the distinction between:

- SQL NULL.
- Empty Strings.
- Empty collections.
- Numeric zero.
- Boolean false.
- Missing values.

Define explicit representations for values that cannot be represented
losslessly using ordinary JSON numbers or Strings.

Consider the following PostgreSQL data types when specifying data
exchange:

- Integer types.
- Arbitrary-precision numeric types.
- Floating-point types.
- Boolean types.
- Character and text types.
- Binary data.
- UUID.
- Date and time types.
- Time zones.
- Intervals.
- JSON and JSONB.
- Arrays.
- Enumerations.
- Composite and user-defined types.

The supported type set shall be explicitly documented and tested.

### 10.3 Query execution

Database operations shall respect:

- PostgreSQL permissions.
- Configured application policies.
- Execution time limits.
- Cancellation.
- Result-size limits.
- Transaction boundaries.
- Resource ownership.

Prefer parameterized statements for supplied values.

Handle PostgreSQL identifiers according to PostgreSQL syntax and
driver capabilities.

Do not rely exclusively on textual SQL classification for enforcing
database access restrictions.

### 10.4 Transaction management

Define transaction ownership explicitly.

Specify:

- Transaction creation.
- Isolation level.
- Read-only behavior.
- Commit.
- Rollback.
- Cancellation.
- Connection ownership.
- Cleanup after failure.
- Behavior after client disconnection.

Introduce client-controlled transactions only through explicitly
agreed requirements and architectural decisions.

## 11. MCP principles

### 11.1 Protocol implementation

Follow an explicitly selected version of the Model Context Protocol.

Document:

- Supported protocol versions.
- Supported transports.
- Capability negotiation.
- Tool discovery.
- Request handling.
- Response handling.
- Cancellation behavior.
- Error representation.
- Compatibility limitations.

Keep PostgreSQL-specific behavior separate from MCP transport
mechanisms.

### 11.2 Tool design

Each exposed tool shall provide:

- A stable and meaningful name.
- A concise description of its purpose.
- A documented input schema.
- A documented result structure.
- Predictable error behavior.
- Explicit access requirements.
- Appropriate execution limits.
- Clearly documented side effects.

Tool descriptions shall allow an AI client to understand when and
how to use a tool.

Prefer focused operations with understandable responsibilities.

Avoid unnecessarily overlapping tools.

### 11.3 Tool results

Tool results shall be:

- Structured.
- Predictable.
- Documented.
- Bounded.
- Suitable for automated processing.
- Understandable by AI clients.
- Consistent across related operations.

Clearly indicate truncation, incomplete results, warnings and
execution failures.

Preserve relevant database metadata where required for correct
interpretation.

### 11.4 Transport independence

Keep application behavior independent of a particular MCP transport
wherever practical.

Potential transports include standard input and output and
HTTP-based communication.

The supported transports shall be determined through architectural
decisions and adopted job specifications.

When using standard input and output for protocol communication,
reserve standard output exclusively for protocol messages.

## 12. Security principles

### 12.1 General principles

Apply least privilege throughout the application.

- Default to restricted, read-only database access.
- Require explicit configuration for write operations.
- Use dedicated PostgreSQL roles with appropriate permissions.
- Enforce restrictions at database and application boundaries.
- Keep credentials outside source code and version control.
- Never expose credentials through MCP responses or logs.
- Validate configuration and tool arguments.
- Bound resource consumption.
- Support cancellation of database operations.
- Treat database content as untrusted data.
- Avoid implicit execution of instructions contained in database
  results.

Authentication, authorization, transport security and audit
requirements shall be addressed before exposing the service beyond
a trusted local environment.

### 12.2 Configuration security

Configuration shall distinguish between:

- Operational settings.
- Database connection information.
- Credential references.
- Access policies.
- Resource limits.
- Transport settings.

Support secure credential handling appropriate to the selected
deployment environment.

Example configurations shall contain placeholders or fictional
credentials only.

### 12.3 Database security

Security-sensitive operations shall require explicit architectural
consideration.

This includes:

- Data modification.
- Schema modification.
- Database administration.
- Function and procedure execution.
- Transaction control.
- Access to system catalogs.
- Access to confidential information.
- Cross-database operations.
- Operations with external side effects.

PostgreSQL permissions shall provide an independent enforcement
boundary.

### 12.4 Operational security

Define appropriate restrictions for:

- Concurrent requests.
- Connection pool sizes.
- Statement execution times.
- Transaction lifetimes.
- Result sizes.
- Request sizes.
- Memory consumption.
- Logging verbosity.
- Network exposure.

Document all relevant defaults and their operational consequences.

## 13. Testing strategy

### 13.1 General principles

Testing is an integral part of every development job and increment.

Every implemented requirement shall have appropriate verification.

Prefer deterministic, reproducible and isolated tests.

Tests shall provide meaningful diagnostics when they fail.

Use Go's standard `testing` package unless an alternative has been
explicitly justified and accepted.

### 13.2 Unit tests

Verify individual functions, methods, types, configuration handling,
data conversion and application behavior independently.

Use table-driven tests where they improve clarity and coverage.

Include successful operations, error conditions and relevant
boundary cases.

### 13.3 Integration tests

Verify PostgreSQL-specific behavior against an actual PostgreSQL
instance using isolated test databases and reproducible fixtures.

Integration tests shall never depend on production databases.

Document:

- Required PostgreSQL versions.
- Required extensions.
- Database initialization.
- Test credentials.
- Fixture creation.
- Test execution.
- Cleanup procedures.

### 13.4 Protocol tests

Verify:

- MCP initialization.
- Capability negotiation.
- Tool discovery.
- Input validation.
- Tool invocation.
- Structured responses.
- Error handling.
- Cancellation.
- Connection termination.

Use deterministic protocol fixtures where appropriate.

### 13.5 End-to-end tests

Verify representative workflows through an MCP client and a
PostgreSQL test instance.

Include realistic combinations of database discovery, metadata
inspection, query execution and result processing.

### 13.6 Operational tests

Verify:

- Startup.
- Shutdown.
- Configuration failures.
- Connection failures.
- Connection recovery.
- Cancellation.
- Resource limits.
- Concurrent requests.
- Cleanup after failures.
- Graceful termination.

### 13.7 Security tests

Verify the configured security boundaries and expected rejection
of unauthorized operations.

Include checks demonstrating that credentials and confidential
configuration information are excluded from diagnostics and
ordinary responses.

### 13.8 Regression tests

Every corrected defect shall receive an appropriate regression
test whenever technically reasonable.

Reference the corresponding increment or job requirement in the
test documentation.

### 13.9 Benchmarks

Introduce benchmarks where performance characteristics influence
architectural or implementation decisions.

Potential benchmark subjects include:

- Result conversion.
- Metadata processing.
- Request handling.
- Large result sets.
- Memory allocation.
- Concurrent operations.

Record relevant execution conditions and avoid unsupported
performance claims.

### 13.10 Standard verification

Apply the following checks where relevant:

```sh
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/pgmcp
make traceability
make check
make dist
```

Additional checks may include:

- Integration tests.
- End-to-end tests.
- Static analysis.
- Dependency verification.
- Vulnerability scanning.
- Coverage analysis.
- Distribution verification.
- Documentation link verification.

Document prerequisites and report unavailable checks explicitly.

## 14. Build and distribution

### 14.1 Executable

The primary executable shall be named `pgmcp`.

The standard local distribution build shall produce:

```text
dist/pgmcp
```

On Windows, use the platform-specific executable suffix.

### 14.2 Makefile

The Makefile shall provide consistent development commands.

| Target | Purpose |
| --- | --- |
| `make help` | Display available build and development targets |
| `make build` | Build the application |
| `make test` | Execute automated unit tests |
| `make test-race` | Execute tests with the race detector |
| `make test-integration` | Execute PostgreSQL integration tests |
| `make test-e2e` | Execute end-to-end tests |
| `make vet` | Execute Go vet |
| `make fmt` | Format Go source files |
| `make check-fmt` | Verify Go formatting without modifying files |
| `make traceability` | Verify documentation and requirement references |
| `make check` | Execute standard verification |
| `make dist` | Build distribution artifacts |
| `make clean` | Remove generated build artifacts |

Introduce each target when the corresponding functionality becomes
available.

Targets for functionality that has not yet been implemented shall
clearly report their status.

They shall never simulate successful verification.

### 14.3 Standard verification target

The `make check` target shall include at least:

- Go formatting verification.
- Go vet.
- Automated unit tests.
- Documentation verification.
- Requirement traceability verification.

Include race detection where supported by the development platform.

Keep infrastructure-dependent integration and end-to-end tests
separately executable.

### 14.4 Distribution

The `make dist` target shall produce a runnable application in
the distribution directory.

Future distribution requirements may include:

- Multiple operating systems.
- Multiple processor architectures.
- Release archives.
- Checksums.
- Container images.
- Software bills of materials.
- Installation packages.

Document the actual supported distribution formats.

### 14.5 Version information

Establish a consistent application versioning strategy.

The executable shall provide version information without requiring
a database connection or MCP client.

Potential build information includes:

- Application version.
- Git commit.
- Build date.
- Go version.
- Target operating system.
- Target architecture.

Determine the final versioning and build metadata conventions
through an architectural decision.

## 15. Product documentation

### 15.1 README.md

Keep the README focused on the product.

Include:

- Purpose.
- Features.
- Requirements.
- Installation.
- Configuration.
- Usage.
- Examples.
- Security considerations.
- Supported platforms.
- Links to additional documentation.

Link to `development/MANIFEST.md` for development conventions.

Keep individual development sessions, implementation progress,
planning history and verification evidence in `development/`.

### 15.2 Product documentation directory

Maintain detailed user and operator documentation in `docs/`.

Potential documents include:

- `docs/getting-started.md`
- `docs/configuration.md`
- `docs/mcp-tools.md`
- `docs/postgresql.md`
- `docs/data-types.md`
- `docs/security.md`
- `docs/deployment.md`
- `docs/operations.md`
- `docs/testing.md`
- `docs/troubleshooting.md`

Create documentation as corresponding functionality becomes
available.

Ensure all published examples describe implemented behavior.

Execute runnable examples during verification wherever practical.

### 15.3 Examples

Maintain reproducible examples in `examples/`.

Potential examples include:

- Minimal configuration.
- Multiple database connections.
- Read-only access.
- Restricted schema access.
- MCP client configuration.
- Database initialization.
- Example queries.
- Deployment configurations.

Examples shall contain no real credentials or confidential data.

Keep examples synchronized with the currently supported application
version.

### 15.4 CHANGELOG.md

Maintain a chronological record of user-facing changes.

Group unreleased changes under:

- Added
- Changed
- Fixed
- Deprecated
- Removed
- Security

Associate completed development jobs and increments with their
identifiers, dates and applicable commit references.

Preserve existing changelog entries and release history.

Keep detailed development evidence in `development/runs/`.

### 15.5 AGENTS.md

Maintain repository-wide instructions for AI development agents.

These instructions shall include:

- Required initial reading.
- Repository inspection.
- Baseline verification.
- Development workflow.
- Requirements identification.
- Architectural decision management.
- Go implementation conventions.
- Mandatory source documentation.
- Source traceability.
- Testing obligations.
- Documentation maintenance.
- Changelog maintenance.
- Verification evidence.
- Handover preparation.
- Commit and publication policy.

Ensure that `AGENTS.md` remains consistent with this manifest.

### 15.6 Documentation language and format

Write all repository documentation and source code comments in
English.

Use UTF-8 encoding.

Use Markdown for documentation.

Use Mermaid for embedded technical diagrams where appropriate.

Prefer relative links between repository documents.

Verify affected documentation links before completing a job or
increment.

## 16. Initial development roadmap

The following roadmap describes the intended development direction.

Individual scopes and acceptance criteria require separate agreement.

| Job | Title | Status |
| --- | --- | --- |
| J-01 | Repository foundation and executable application | Initial proposal |
| J-02 | Configuration and PostgreSQL connectivity | Draft |
| J-03 | MCP server and protocol foundation | Draft |
| J-04 | Database and schema discovery | Draft |
| J-05 | Controlled read-only SQL execution | Draft |
| J-06 | PostgreSQL data types and structured results | Draft |
| J-07 | Access control, policies and operational limits | Draft |
| J-08 | Controlled data modification and transactions | Draft |
| J-09 | Integration, deployment and operational readiness | Draft |

Security requirements apply from the first relevant implementation
job onward.

The roadmap may be revised as architectural decisions and practical
experience provide new information.

Do not implement draft jobs implicitly during earlier development
jobs.

## 17. First development job

### 17.1 J-01 — Repository foundation and executable application

J-01 shall establish the project foundation, development conventions,
initial architecture and a runnable Go application.

The following scope provides the initial input for preparing the
versioned J-01 specification.

### 17.2 Repository foundation

- Inspect the existing repository.
- Verify its Git status and baseline.
- Preserve existing files and owner work.
- Establish the Go module using the repository's actual module path.
- Establish the agreed Go version.
- Create the initial repository structure.
- Create the `cmd/pgmcp/` application entry point.
- Create the required development directories.
- Establish `.gitignore`.
- Preserve or establish the agreed license.

### 17.3 Development foundation

- Create the initial `AGENTS.md`.
- Create the development planning index.
- Establish the job specification conventions.
- Establish the increment specification conventions.
- Establish the requirement identification conventions.
- Establish the acceptance criteria conventions.
- Establish the traceability matrix format.
- Establish the architectural decision record conventions.
- Establish the architectural decision index.
- Establish the agent instruction conventions.
- Establish the verification evidence conventions.
- Establish the handover conventions.
- Create the initial development document templates.

### 17.4 Initial architectural decisions

Prepare and create initial ADRs addressing at least:

- Repository structure and Go module organization.
- Application architecture and package boundaries.
- Development workflow and requirement traceability.
- Source documentation conventions.
- Build, testing and distribution strategy.

Discuss and document relevant alternatives and their consequences.

Assign final ADR identifiers when preparing J-01.

### 17.5 Initial executable

- Implement a minimal command-line application.
- Provide command-line help.
- Provide application version information.
- Handle invalid command-line arguments.
- Establish meaningful process exit codes.
- Establish the application lifecycle.
- Establish initial error handling conventions.
- Verify startup without a PostgreSQL connection.
- Verify startup without an MCP client.

The executable shall be named `pgmcp`.

### 17.6 Documentation and traceability tooling

- Implement automated Go source documentation verification.
- Implement requirement reference verification.
- Implement architectural decision reference verification.
- Implement acceptance criterion reference verification.
- Implement traceability coverage reporting.
- Integrate verification into the Makefile.
- Provide automated tests for the verification tool.
- Verify the verification tool's own documentation and traceability.
- Verify traceability against the initial application implementation.

The initial implementation shall establish the documentation and
traceability requirements from the beginning of development.

### 17.7 Build and testing

- Create the initial Makefile.
- Implement applicable build and verification targets.
- Establish initial automated tests.
- Verify command-line behavior.
- Verify error handling.
- Verify Go formatting.
- Verify Go vet.
- Verify race detection where supported.
- Verify documentation and traceability.
- Verify that `make dist` produces a runnable `dist/pgmcp`.

### 17.8 Product documentation

- Create the initial README.
- Create the initial changelog.
- Document build and development commands.
- Document the initial executable.
- Document the development workflow.
- Document the traceability verification tool.
- Verify all initial documentation links and runnable examples.

### 17.9 Completion

- Complete the J-01 traceability matrix.
- Record actual verification evidence.
- Update the planning index.
- Document remaining limitations.
- Prepare the initial J-02 handover.
- Leave the implementation ready for owner review.

### 17.10 Exclusions

The following functionality remains outside J-01 unless explicitly
agreed otherwise:

- PostgreSQL connectivity.
- PostgreSQL driver selection and implementation.
- MCP protocol implementation.
- MCP transport implementation.
- Database discovery.
- SQL execution.
- Database access policies.
- Production deployment infrastructure.
- Container images.

Before implementation, prepare the versioned J-01 specification,
individually identified requirements and constraints, numbered
acceptance criteria, implementation plan and applicable architectural
decisions.

## 18. Definition of done

A development job or increment is ready for owner review when all
applicable conditions have been addressed.

### 18.1 Requirements

- The agreed scope has been implemented.
- Every requirement and constraint has a stable identifier.
- Every acceptance criterion has a stable identifier.
- Every acceptance criterion references its applicable requirements.
- Every requirement has an identified verification procedure.
- Scope changes have been documented.
- Explicit exclusions have been respected.

### 18.2 Architecture

- All relevant architectural decisions have been recorded.
- Required ADRs have been prepared and accepted.
- Architectural consequences have been considered.
- The architectural decision index is current.
- Implementation follows applicable architectural decisions.

### 18.3 Implementation

- The implementation follows Go conventions.
- Package responsibilities remain clear.
- Resource ownership is documented.
- Error handling is consistent.
- Cancellation and cleanup requirements have been addressed.
- No unnecessary production dependencies have been introduced.

### 18.4 Documentation

- Every maintained Go type has human-readable documentation.
- Every maintained Go function has human-readable documentation.
- Every maintained Go method has human-readable documentation.
- Every maintained package-level variable has human-readable
  documentation.
- Every maintained package-level constant has human-readable
  documentation.
- Exported and unexported declarations follow the same conventions.
- Product documentation reflects actual behavior.
- Examples reflect the current implementation.
- The changelog has been updated.
- Relevant documentation links have been verified.

### 18.5 Traceability

- The traceability matrix is complete and current.
- All maintained declarations contain applicable traceability
  references.
- Tests identify the requirements and acceptance criteria they
  verify.
- All identifiers resolve to existing specifications or decisions.
- Automated documentation and traceability verification passes.
- Human review confirms that comments explain the purpose and
  relevant behavior of the implementation.

### 18.6 Verification

- Appropriate automated tests have passed.
- Relevant integration tests have been executed.
- Relevant end-to-end tests have been executed.
- Required manual checks have been performed or identified as pending.
- Go formatting checks have passed.
- Applicable static checks have passed.
- Race detection has passed where supported.
- Distribution artifacts have been verified where applicable.
- Runnable documentation examples have been executed where practical.
- Failed and skipped checks have been recorded honestly.

### 18.7 Development records

- Planning records reflect the current status.
- Verification evidence has been recorded.
- Remaining limitations are documented.
- Relevant dependencies have been updated.
- The next handover has been prepared where appropriate.
- Existing owner work has been preserved.
- Changes remain uncommitted and unpushed unless explicitly requested.

A job with outstanding mandatory verification shall remain explicitly
identified as partially verified or blocked.

Implementation, verification, owner acceptance, commit and publication
are separate states.

## 19. Decision authority

The project owner determines:

- Product direction.
- Development priorities.
- Functional scope.
- Architectural preferences.
- Dependency acceptance.
- Security requirements.
- Compatibility expectations.
- Acceptance of completed work.
- Release and publication decisions.

Development agents may:

- Investigate alternatives.
- Identify risks.
- Identify inconsistencies.
- Recommend improvements.
- Prepare specifications.
- Prepare architectural decisions.
- Implement agreed requirements.
- Execute verification.
- Maintain development knowledge.

Significant changes to product behavior, architectural boundaries or
the development strategy require explicit agreement.

Development agents shall exercise independent technical judgment,
explain relevant trade-offs and identify better alternatives when
appropriate.

Preserve simplicity, clarity, reliability, traceability and
maintainability throughout the evolution of Tideland Go PgMCP.
