package checker

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// specFileRE matches job and increment specification file names.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-03@1
var specFileRE = regexp.MustCompile(`^((?:J|INC)-\d+@\d+)\.md$`)

// adrFileRE matches architectural decision record file names.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-03@1
var adrFileRE = regexp.MustCompile(`^(ADR-\d+@\d+)\.md$`)

// headingRE matches requirement and acceptance criterion headings.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-03@1
var headingRE = regexp.MustCompile(`^### ((FR|NFR|CON|AC)-\d+) — `)

// statusRE matches the status line of a specification.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-03@1
var statusRE = regexp.MustCompile(`^- Status: ([A-Za-z ]+)`)

// adoptedStates lists the specification states in which requirements
// count as adopted and must be covered.
//
// Implements: J-01@1/FR-14
//
// Follows: ADR-03@1
var adoptedStates = map[string]bool{
	"Accepted": true, "Planned": true, "In progress": true, "Implemented": true,
	"Verified": true, "Review pending": true, "Reviewed": true,
	"Committed": true, "Published": true,
}

// spec is a parsed job or increment specification.
//
// Implements: J-01@1/FR-13, J-01@1/FR-14
//
// Follows: ADR-03@1
type spec struct {
	// id is the identifier with revision, for example "J-01@1".
	id string
	// file is the repository-relative path.
	file string
	// adopted reports whether the requirements must be covered.
	adopted bool
	// reqs maps requirement identifiers to their heading lines.
	reqs map[string]int
	// acReqs maps acceptance criteria to the requirements they verify.
	acReqs map[string][]string
}

// index holds all identifiers that references may resolve to.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-03@1
type index struct {
	// specs maps specification identifiers to their content.
	specs map[string]*spec
	// ids contains all fully qualified requirement, constraint and
	// acceptance criterion identifiers and all ADR identifiers.
	ids map[string]bool
}

// loadIndex reads jobs, increments and decisions below root.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-03@1
func loadIndex(root string) (*index, []Violation, error) {
	idx := &index{specs: map[string]*spec{}, ids: map[string]bool{}}
	for _, dir := range []string{"jobs", "increments"} {
		files, err := listDir(filepath.Join(root, "development", dir))
		if err != nil {
			return nil, nil, err
		}
		for _, f := range files {
			m := specFileRE.FindStringSubmatch(f)
			if m == nil {
				continue
			}
			rel := "development/" + dir + "/" + f
			sp, err := parseSpec(filepath.Join(root, filepath.FromSlash(rel)), rel, m[1])
			if err != nil {
				return nil, nil, err
			}
			idx.specs[sp.id] = sp
			for req := range sp.reqs {
				idx.ids[sp.id+"/"+req] = true
			}
			for ac := range sp.acReqs {
				idx.ids[sp.id+"/"+ac] = true
			}
		}
	}
	files, err := listDir(filepath.Join(root, "development", "decisions"))
	if err != nil {
		return nil, nil, err
	}
	for _, f := range files {
		if m := adrFileRE.FindStringSubmatch(f); m != nil {
			idx.ids[m[1]] = true
		}
	}
	return idx, nil, nil
}

// listDir returns the sorted names of the entries in dir. A missing
// directory yields no entries.
//
// Implements: J-01@1/FR-13, J-01@1/NFR-05
//
// Follows: ADR-03@1
func listDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names, nil
}

// parseSpec extracts requirements, acceptance criteria and the adoption
// state from a specification file.
//
// Implements: J-01@1/FR-13, J-01@1/FR-14
//
// Follows: ADR-03@1
func parseSpec(path, rel, id string) (*spec, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sp := &spec{id: id, file: rel, reqs: map[string]int{}, acReqs: map[string][]string{}}
	currentAC := ""
	line := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		text := sc.Text()
		if m := statusRE.FindStringSubmatch(text); m != nil {
			sp.adopted = adoptedStates[strings.TrimSpace(m[1])]
		}
		if m := headingRE.FindStringSubmatch(text); m != nil {
			currentAC = ""
			if m[2] == "AC" {
				currentAC = m[1]
				sp.acReqs[currentAC] = nil
			} else {
				sp.reqs[m[1]] = line
			}
			continue
		}
		if strings.HasPrefix(text, "## ") {
			currentAC = ""
		}
		if currentAC != "" && strings.HasPrefix(text, "Requirements: ") {
			for _, r := range strings.Split(strings.TrimPrefix(text, "Requirements: "), ",") {
				r = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(r), "."))
				if r != "" {
					sp.acReqs[currentAC] = append(sp.acReqs[currentAC], r)
				}
			}
		}
	}
	return sp, sc.Err()
}
