package checker

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// matrixRowRE matches a requirement row of a planning traceability matrix.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-03@1
var matrixRowRE = regexp.MustCompile(`^\|\s*((?:FR|NFR|CON)-\d+)\s*\|(.*)\|\s*$`)

// matrixRow holds the evidence cells of one matrix row.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-03@1
type matrixRow struct {
	// implemented is true when the implementation cell is filled.
	implemented bool
	// verified is true when the verification cell is filled.
	verified bool
	// line is the source line of the row.
	line int
}

// matrix maps a specification identifier to its matrix rows.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-03@1
type matrix map[string]map[string]matrixRow

// loadMatrices reads the planning record of each adopted specification
// and reports rows that name unknown requirements.
//
// Implements: J-01@1/FR-14, J-01@1/FR-15
//
// Follows: ADR-03@1
func loadMatrices(root string, idx *index) (matrix, []Violation, error) {
	m := matrix{}
	var vs []Violation
	ids := make([]string, 0, len(idx.specs))
	for id := range idx.specs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		sp := idx.specs[id]
		if !sp.adopted {
			continue
		}
		base := id[:strings.Index(id, "@")]
		rel := "development/plan/" + base + ".md"
		f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
		if os.IsNotExist(err) {
			vs = append(vs, Violation{File: sp.file, Line: 1, Decl: id, Category: "missing-plan",
				Message: "adopted specification has no planning record " + rel})
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		rows := map[string]matrixRow{}
		line := 0
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line++
			mm := matrixRowRE.FindStringSubmatch(sc.Text())
			if mm == nil {
				continue
			}
			cells := strings.Split(mm[2], "|")
			if len(cells) < 4 {
				continue
			}
			row := matrixRow{line: line, implemented: filled(cells[2]), verified: filled(cells[3])}
			rows[mm[1]] = row
			if _, ok := sp.reqs[mm[1]]; !ok {
				vs = append(vs, Violation{File: rel, Line: line, Decl: mm[1],
					Category: "unknown-matrix-requirement", Message: "matrix row names a requirement missing in " + id})
			}
		}
		err = sc.Err()
		f.Close()
		if err != nil {
			return nil, nil, err
		}
		m[id] = rows
	}
	return m, vs, nil
}

// filled reports whether a matrix cell contains evidence.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-03@1
func filled(cell string) bool {
	c := strings.TrimSpace(cell)
	return c != "" && c != "—" && c != "-"
}

// computeCoverage determines, for every requirement of every adopted
// specification, whether it is implemented and verified. Evidence comes
// from Implements and Verifies paragraphs in Go sources, from acceptance
// criteria verified by tests, and from filled planning matrix cells.
// Uncovered requirements are reported as violations.
//
// Implements: J-01@1/FR-14, J-01@1/FR-15, J-01@1/NFR-05
//
// Follows: ADR-03@1
func computeCoverage(idx *index, use *usage, m matrix) ([]Coverage, []Violation) {
	var cov []Coverage
	var vs []Violation
	ids := make([]string, 0, len(idx.specs))
	for id := range idx.specs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		sp := idx.specs[id]
		if !sp.adopted {
			continue
		}
		reqs := make([]string, 0, len(sp.reqs))
		for r := range sp.reqs {
			reqs = append(reqs, r)
		}
		sort.Strings(reqs)
		for _, r := range reqs {
			full := id + "/" + r
			row, hasRow := m[id][r]
			c := Coverage{Req: full,
				Implemented: use.implements[full] || row.implemented,
				Verified:    use.verifies[full] || row.verified}
			for ac, acReqs := range sp.acReqs {
				if !use.verifies[id+"/"+ac] {
					continue
				}
				for _, ar := range acReqs {
					if ar == r {
						c.Verified = true
					}
				}
			}
			cov = append(cov, c)
			add := func(msg string) {
				vs = append(vs, Violation{File: sp.file, Line: sp.reqs[r], Decl: full, Category: "coverage", Message: msg})
			}
			if !hasRow {
				add("requirement has no row in the planning traceability matrix")
			}
			if !c.Implemented {
				add("requirement has no documented implementation")
			}
			if !c.Verified {
				add("requirement has no documented verification")
			}
		}
	}
	return cov, vs
}
