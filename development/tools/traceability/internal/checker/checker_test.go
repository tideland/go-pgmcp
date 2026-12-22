package checker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureSpec is an adopted specification with two requirements and one
// acceptance criterion.
//
// Verifies: J-01@1/AC-07
const fixtureSpec = `# J-01@1 — Fixture

- Status: Accepted

### FR-01 — First
text

### FR-02 — Second
text

### AC-01 — Criterion
Requirements: FR-01.
`

// fixturePlan is a planning record whose matrix documents only FR-02.
//
// Verifies: J-01@1/AC-09
const fixturePlan = `# Plan

| Requirement | Decision | Acceptance | Implementation | Verification | Status |
| --- | --- | --- | --- | --- | --- |
| FR-01 | — | AC-01 | — | — | Planned |
| FR-02 | — | — | Makefile | manual | Verified |
`

// writeTree writes the files of a fixture repository below a new
// temporary directory and returns its path.
//
// Verifies: J-01@1/AC-07
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// runFixture verifies a fixture repository and fails the test on I/O errors.
//
// Verifies: J-01@1/AC-07
func runFixture(t *testing.T, files map[string]string) *Result {
	t.Helper()
	res, err := Run(writeTree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// find returns the violations with the given category, ignoring the
// structure violations that minimal fixtures always cause.
//
// Verifies: J-01@1/AC-07
func find(res *Result, category string) []Violation {
	var out []Violation
	for _, v := range res.Violations {
		if v.Category == category {
			out = append(out, v)
		}
	}
	return out
}

// TestDocumentationChecks verifies detection of missing documentation,
// wrong prefixes, missing traceability and undocumented grouped specs,
// including file, line and declaration in the diagnostics.
//
// Verifies: J-01@1/FR-12, J-01@1/FR-15, J-01@1/AC-07
func TestDocumentationChecks(t *testing.T) {
	res := runFixture(t, map[string]string{
		"development/jobs/J-01@1.md": fixtureSpec,
		"development/plan/J-01.md":   fixturePlan,
		"a/a.go": `// Package a is a fixture.
//
// Implements: J-01@1/FR-01
package a

type NoDoc struct{}

// Wrong does something.
//
// Implements: J-01@1/FR-01
func Named() {}

// Plain has no traceability.
func Plain() {}

const (
	// Grouped is documented.
	//
	// Implements: J-01@1/FR-01
	Grouped = 1
	Undocumented = 2
)

// Iface is an interface.
//
// Implements: J-01@1/FR-01
type Iface interface {
	Method()
}
`,
	})
	want := map[string][]string{
		"missing-doc":          {"NoDoc", "Undocumented", "Iface.Method"},
		"doc-prefix":           {"Named"},
		"missing-traceability": {"Plain"},
	}
	for cat, decls := range want {
		got := find(res, cat)
		if len(got) != len(decls) {
			t.Fatalf("%s: got %v, want declarations %v", cat, got, decls)
		}
		for i, v := range got {
			if v.File != "a/a.go" || v.Line == 0 {
				t.Errorf("%s: missing file or line in %v", cat, v)
			}
			found := false
			for _, d := range decls {
				found = found || d == v.Decl
			}
			if !found {
				t.Errorf("%s[%d]: unexpected declaration %q", cat, i, v.Decl)
			}
		}
	}
	if s := find(res, "missing-doc")[0].String(); !strings.Contains(s, "a/a.go:") {
		t.Errorf("String() = %q", s)
	}
}

// TestReferenceChecks verifies detection of malformed, unresolved and
// wrongly typed references and the acceptance of valid ones.
//
// Verifies: J-01@1/FR-13, J-01@1/FR-15, J-01@1/AC-08
func TestReferenceChecks(t *testing.T) {
	res := runFixture(t, map[string]string{
		"development/jobs/J-01@1.md":        fixtureSpec,
		"development/plan/J-01.md":          fixturePlan,
		"development/decisions/ADR-01@1.md": "# ADR\n",
		"a/a.go": `// Package a is a fixture.
//
// Implements: J-01@1/FR-01
//
// Follows: ADR-01@1
package a

// Bad has broken references.
//
// Implements: FR-01, J-01@1/FR-99, J-01@1/AC-01
//
// Follows: ADR-09@1
func Bad() {}
`,
	})
	if got := find(res, "invalid-reference"); len(got) != 1 || got[0].Ref != "FR-01" {
		t.Errorf("invalid-reference: %v", got)
	}
	if got := find(res, "unresolved-reference"); len(got) != 2 {
		t.Errorf("unresolved-reference: %v", got)
	}
	if got := find(res, "wrong-reference-kind"); len(got) != 1 || got[0].Ref != "J-01@1/AC-01" {
		t.Errorf("wrong-reference-kind: %v", got)
	}
}

// TestCoverage verifies coverage derived from source references, verified
// acceptance criteria and matrix evidence, and the report ordering.
//
// Verifies: J-01@1/FR-14, J-01@1/NFR-05, J-01@1/AC-09
func TestCoverage(t *testing.T) {
	res := runFixture(t, map[string]string{
		"development/jobs/J-01@1.md": fixtureSpec,
		"development/plan/J-01.md":   fixturePlan,
		"a/a.go": `// Package a is a fixture.
//
// Implements: J-01@1/FR-01
package a
`,
		"a/a_test.go": `package a

import "testing"

// TestA verifies a criterion.
//
// Verifies: J-01@1/AC-01
func TestA(t *testing.T) {}
`,
	})
	if len(res.Coverage) != 2 {
		t.Fatalf("coverage: %v", res.Coverage)
	}
	for i, want := range []Coverage{
		{Req: "J-01@1/FR-01", Implemented: true, Verified: true},
		{Req: "J-01@1/FR-02", Implemented: true, Verified: true},
	} {
		if res.Coverage[i] != want {
			t.Errorf("coverage[%d] = %v, want %v", i, res.Coverage[i], want)
		}
	}
	if got := find(res, "coverage"); len(got) != 0 {
		t.Errorf("unexpected coverage violations: %v", got)
	}

	res = runFixture(t, map[string]string{
		"development/jobs/J-01@1.md": fixtureSpec,
		"development/plan/J-01.md":   "# Plan\n",
	})
	if got := find(res, "coverage"); len(got) != 6 {
		t.Errorf("coverage violations = %d, want 6: %v", len(got), got)
	}
}

// TestDocumentChecks verifies structure, ADR section, ADR index and link
// checks, and that generated files and fenced links are ignored.
//
// Verifies: J-01@1/FR-07, J-01@1/FR-11, J-01@1/FR-17, J-01@1/AC-05, J-01@1/AC-06
func TestDocumentChecks(t *testing.T) {
	res := runFixture(t, map[string]string{
		"development/decisions/ADR-01@1.md": "# ADR\n\n## 5. Context\n",
		"development/decisions/README.md":   "# Index\n",
		"README.md":                         "[ok](development/decisions/README.md) [bad](missing.md)\n```\n[ignored](nothing.md)\n```\n",
		"gen.go":                            "// Code generated by tool. DO NOT EDIT.\n\npackage x\n\nfunc Undocumented() {}\n",
	})
	if got := find(res, "broken-link"); len(got) != 1 || got[0].Ref != "missing.md" || got[0].Line != 1 {
		t.Errorf("broken-link: %v", got)
	}
	if got := find(res, "adr-section"); len(got) != 8 {
		t.Errorf("adr-section: %v", got)
	}
	if got := find(res, "adr-index"); len(got) != 1 {
		t.Errorf("adr-index: %v", got)
	}
	if got := find(res, "missing-path"); len(got) == 0 {
		t.Error("expected missing-path violations")
	}
	if got := find(res, "missing-doc"); len(got) != 0 {
		t.Errorf("generated file was checked: %v", got)
	}
}
