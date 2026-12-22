package checker

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// requiredPaths lists files and directories that the repository
// structure must contain.
//
// Implements: J-01@1/FR-07, J-01@1/FR-08, J-01@1/FR-09, J-01@1/FR-10
//
// Follows: ADR-01@1, ADR-03@1
var requiredPaths = []string{
	"AGENTS.md", "CHANGELOG.md", "LICENSE", "Makefile", "README.md", "go.mod",
	"cmd/pgmcp/main.go", "internal", "docs", "examples",
	"development/MANIFEST.md",
	"development/agents/README.md", "development/decisions/README.md",
	"development/handover/README.md", "development/increments/README.md",
	"development/jobs/README.md", "development/plan/README.md",
	"development/queries/README.md", "development/runs/README.md",
	"development/templates/ADR.md", "development/templates/AGENT.md",
	"development/templates/HANDOVER.md", "development/templates/INCREMENT.md",
	"development/templates/JOB.md", "development/templates/PLAN.md",
	"development/templates/QUERY.md", "development/templates/RUN.md",
	"development/tools/traceability",
}

// adrSectionRE matches the numbered section headings of an ADR.
//
// Implements: J-01@1/FR-11
//
// Follows: ADR-03@1
var adrSectionRE = regexp.MustCompile(`^## (\d+)\. `)

// linkRE matches Markdown inline links.
//
// Implements: J-01@1/FR-17
//
// Follows: ADR-03@1
var linkRE = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// checkDocuments verifies the repository structure, ADR completeness and
// index, and Markdown links.
//
// Implements: J-01@1/FR-07, J-01@1/FR-11, J-01@1/FR-17, J-01@1/FR-15
//
// Follows: ADR-03@1
func checkDocuments(root string) ([]Violation, error) {
	var vs []Violation
	for _, p := range requiredPaths {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
			vs = append(vs, Violation{File: p, Line: 0, Decl: p, Category: "missing-path",
				Message: "required repository path does not exist"})
		}
	}
	adr, err := checkADRs(root)
	if err != nil {
		return nil, err
	}
	links, err := checkLinks(root)
	if err != nil {
		return nil, err
	}
	return append(append(vs, adr...), links...), nil
}

// checkADRs verifies that every ADR contains sections 5 to 13 and is
// listed in the decision index.
//
// Implements: J-01@1/FR-11, J-01@1/FR-15
//
// Follows: ADR-03@1
func checkADRs(root string) ([]Violation, error) {
	var vs []Violation
	dir := filepath.Join(root, "development", "decisions")
	names, err := listDir(dir)
	if err != nil {
		return nil, err
	}
	index, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	for _, n := range names {
		m := adrFileRE.FindStringSubmatch(n)
		if m == nil {
			continue
		}
		rel := "development/decisions/" + n
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return nil, err
		}
		have := map[string]bool{}
		for _, l := range strings.Split(string(data), "\n") {
			if s := adrSectionRE.FindStringSubmatch(l); s != nil {
				have[s[1]] = true
			}
		}
		for i := 5; i <= 13; i++ {
			if !have[strconv.Itoa(i)] {
				vs = append(vs, Violation{File: rel, Line: 1, Decl: m[1], Category: "adr-section",
					Message: "missing required section " + strconv.Itoa(i)})
			}
		}
		if !strings.Contains(string(index), "["+m[1]+"]") {
			vs = append(vs, Violation{File: rel, Line: 1, Decl: m[1], Category: "adr-index",
				Message: "ADR is not listed in development/decisions/README.md"})
		}
	}
	return vs, nil
}

// checkLinks verifies that relative Markdown links outside fenced code
// blocks resolve to existing files or directories.
//
// Implements: J-01@1/FR-17, J-01@1/FR-15
//
// Follows: ADR-03@1
func checkLinks(root string) ([]Violation, error) {
	var vs []Violation
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && skippedDirs[d.Name()] {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, ".md") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(root, path)
		inFence := false
		line := 0
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line++
			text := sc.Text()
			if strings.HasPrefix(strings.TrimSpace(text), "```") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			for _, m := range linkRE.FindAllStringSubmatch(text, -1) {
				target := m[1]
				if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
					continue
				}
				target, _, _ = strings.Cut(target, "#")
				if _, err := os.Stat(filepath.Join(filepath.Dir(path), filepath.FromSlash(target))); err != nil {
					vs = append(vs, Violation{File: filepath.ToSlash(rel), Line: line, Decl: "link",
						Category: "broken-link", Message: "link target does not exist", Ref: m[1]})
				}
			}
		}
		err = sc.Err()
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	return vs, nil
}
