// Package checker implements the documentation and traceability
// verification of the repository: Go source documentation, traceability
// references, requirement coverage, architectural decision records,
// repository structure and Markdown links.
//
// The package reads the repository only and holds no state between calls
// to Run, so it is safe for concurrent use on different roots.
//
// Implements: J-01@1/FR-12, J-01@1/FR-13, J-01@1/FR-14, J-01@1/FR-15, J-01@1/NFR-03, J-01@1/NFR-05
//
// Follows: ADR-03@1, ADR-04@1
package checker

import (
	"fmt"
	"sort"
)

// Violation describes a single failed check.
//
// Implements: J-01@1/FR-15
//
// Follows: ADR-04@1
type Violation struct {
	// File is the slash-separated path relative to the repository root.
	File string
	// Line is the 1-based source line, or 0 when not applicable.
	Line int
	// Decl names the affected declaration or document element.
	Decl string
	// Category classifies the violation, for example "missing-doc".
	Category string
	// Message is the human-readable diagnostic.
	Message string
	// Ref is the offending reference, if the violation concerns one.
	Ref string
}

// String formats the violation as "file:line: [category] decl: message".
//
// Implements: J-01@1/FR-15
//
// Follows: ADR-04@1
func (v Violation) String() string {
	s := fmt.Sprintf("%s:%d: [%s] %s: %s", v.File, v.Line, v.Category, v.Decl, v.Message)
	if v.Ref != "" {
		s += fmt.Sprintf(" (reference %q)", v.Ref)
	}
	return s
}

// Coverage reports whether a requirement is implemented and verified.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-03@1
type Coverage struct {
	// Req is the fully qualified requirement identifier.
	Req string
	// Implemented is true when source code or the planning matrix
	// documents an implementation.
	Implemented bool
	// Verified is true when tests or the planning matrix document a
	// verification.
	Verified bool
}

// Result is the outcome of a verification run.
//
// Implements: J-01@1/FR-14, J-01@1/FR-15
//
// Follows: ADR-03@1
type Result struct {
	// Violations lists all failed checks in deterministic order.
	Violations []Violation
	// Coverage lists adopted requirements in deterministic order.
	Coverage []Coverage
}

// Run verifies the repository rooted at root and returns all violations
// and the requirement coverage. Output ordering is deterministic. An error
// is returned only when the repository cannot be read.
//
// Implements: J-01@1/FR-12, J-01@1/FR-13, J-01@1/FR-14, J-01@1/FR-15, J-01@1/NFR-05
//
// Follows: ADR-03@1, ADR-04@1
func Run(root string) (*Result, error) {
	res := &Result{}

	idx, vs, err := loadIndex(root)
	if err != nil {
		return nil, fmt.Errorf("load specifications: %w", err)
	}
	res.Violations = append(res.Violations, vs...)

	usage, vs, err := scanGo(root, idx)
	if err != nil {
		return nil, fmt.Errorf("scan go sources: %w", err)
	}
	res.Violations = append(res.Violations, vs...)

	matrix, vs, err := loadMatrices(root, idx)
	if err != nil {
		return nil, fmt.Errorf("load planning matrices: %w", err)
	}
	res.Violations = append(res.Violations, vs...)

	cov, vs := computeCoverage(idx, usage, matrix)
	res.Coverage = cov
	res.Violations = append(res.Violations, vs...)

	vs, err = checkDocuments(root)
	if err != nil {
		return nil, fmt.Errorf("check documents: %w", err)
	}
	res.Violations = append(res.Violations, vs...)

	sort.SliceStable(res.Violations, func(i, j int) bool {
		a, b := res.Violations[i], res.Violations[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Message < b.Message
	})
	return res, nil
}
