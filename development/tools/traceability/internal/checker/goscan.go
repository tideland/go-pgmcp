package checker

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// refRE matches a fully qualified requirement, constraint or acceptance
// criterion reference.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-04@1
var refRE = regexp.MustCompile(`^(?:J|INC)-\d+@\d+/(FR|NFR|CON|AC)-\d+$`)

// adrRefRE matches a fully qualified architectural decision reference.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-04@1
var adrRefRE = regexp.MustCompile(`^ADR-\d+@\d+$`)

// generatedRE matches the marker of generated Go files.
//
// Implements: J-01@1/FR-12
//
// Follows: ADR-04@1
var generatedRE = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)

// skippedDirs lists directories that never contain maintained sources.
//
// Implements: J-01@1/FR-12
//
// Follows: ADR-04@1
var skippedDirs = map[string]bool{".git": true, "dist": true, "testdata": true, "vendor": true}

// usage records which identifiers are referenced from Go sources.
//
// Implements: J-01@1/FR-13, J-01@1/FR-14
//
// Follows: ADR-04@1
type usage struct {
	// implements contains requirements named in Implements paragraphs.
	implements map[string]bool
	// verifies contains requirements and criteria named in Verifies
	// paragraphs.
	verifies map[string]bool
}

// pkgInfo tracks the documentation state of a non-test package.
//
// Implements: J-01@1/FR-12
//
// Follows: ADR-04@1
type pkgInfo struct {
	// firstFile is where a missing package comment is reported.
	firstFile string
	// documented is true once any file carries a package comment.
	documented bool
}

// scanner holds the state of a single Go source scan.
//
// Implements: J-01@1/FR-12, J-01@1/FR-13
//
// Follows: ADR-04@1
type scanner struct {
	// idx resolves references.
	idx *index
	// use collects referenced identifiers.
	use *usage
	// vs collects violations.
	vs []Violation
	// pkgs maps directory and package name to documentation state.
	pkgs map[string]*pkgInfo
	// fset provides positions for the file being scanned.
	fset *token.FileSet
	// rel is the relative path of the file being scanned.
	rel string
	// test reports whether the file being scanned is a test file.
	test bool
}

// scanGo verifies all maintained Go files below root.
//
// Implements: J-01@1/FR-12, J-01@1/FR-13, J-01@1/FR-15
//
// Follows: ADR-04@1
func scanGo(root string, idx *index) (*usage, []Violation, error) {
	s := &scanner{
		idx:  idx,
		use:  &usage{implements: map[string]bool{}, verifies: map[string]bool{}},
		pkgs: map[string]*pkgInfo{},
	}
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skippedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	for _, path := range files {
		if err := s.scanFile(root, path); err != nil {
			return nil, nil, err
		}
	}
	keys := make([]string, 0, len(s.pkgs))
	for k := range s.pkgs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if p := s.pkgs[k]; !p.documented {
			s.vs = append(s.vs, Violation{File: p.firstFile, Line: 1, Decl: "package",
				Category: "missing-doc", Message: "package has no package comment"})
		}
	}
	return s.use, s.vs, nil
}

// scanFile parses and verifies a single Go file.
//
// Implements: J-01@1/FR-12, J-01@1/FR-13
//
// Follows: ADR-04@1
func (s *scanner) scanFile(root, path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if generatedRE.Match(src) {
		return nil
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	s.rel = filepath.ToSlash(rel)
	s.test = strings.HasSuffix(path, "_test.go")
	s.fset = token.NewFileSet()
	file, err := parser.ParseFile(s.fset, path, src, parser.ParseComments)
	if err != nil {
		s.vs = append(s.vs, Violation{File: s.rel, Line: 1, Decl: "file",
			Category: "parse-error", Message: err.Error()})
		return nil
	}

	if !s.test {
		key := filepath.Dir(path) + "\x00" + file.Name.Name
		p := s.pkgs[key]
		if p == nil {
			p = &pkgInfo{firstFile: s.rel}
			s.pkgs[key] = p
		}
		if file.Doc != nil {
			p.documented = true
			s.checkDoc("package "+file.Name.Name, file.Name.Name, file.Name.Pos(), file.Doc, true)
		}
	}

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			s.checkDoc(d.Name.Name, d.Name.Name, d.Name.Pos(), d.Doc, false)
		case *ast.GenDecl:
			s.checkGenDecl(d)
		}
	}
	return nil
}

// checkGenDecl verifies the specs of a type, variable or constant
// declaration. Grouped specs require individual documentation.
//
// Implements: J-01@1/FR-12
//
// Follows: ADR-04@1
func (s *scanner) checkGenDecl(d *ast.GenDecl) {
	if d.Tok == token.IMPORT {
		return
	}
	grouped := d.Lparen.IsValid()
	for _, sp := range d.Specs {
		switch v := sp.(type) {
		case *ast.TypeSpec:
			doc := v.Doc
			if !grouped && doc == nil {
				doc = d.Doc
			}
			s.checkDoc(v.Name.Name, v.Name.Name, v.Name.Pos(), doc, false)
			if it, ok := v.Type.(*ast.InterfaceType); ok {
				for _, m := range it.Methods.List {
					for _, n := range m.Names {
						s.checkDoc(v.Name.Name+"."+n.Name, n.Name, n.Pos(), m.Doc, false)
					}
				}
			}
		case *ast.ValueSpec:
			doc := v.Doc
			if !grouped && doc == nil {
				doc = d.Doc
			}
			for _, n := range v.Names {
				if n.Name != "_" {
					s.checkDoc(n.Name, n.Name, n.Pos(), doc, false)
					break
				}
			}
		}
	}
}

// checkDoc verifies one declaration's documentation comment and
// traceability paragraphs. Declarations in test files require a Verifies
// paragraph, all others an Implements paragraph.
//
// Implements: J-01@1/FR-12, J-01@1/FR-13, J-01@1/FR-15
//
// Follows: ADR-04@1
func (s *scanner) checkDoc(decl, name string, pos token.Pos, doc *ast.CommentGroup, pkg bool) {
	line := s.fset.Position(pos).Line
	add := func(cat, msg, ref string) {
		s.vs = append(s.vs, Violation{File: s.rel, Line: line, Decl: decl, Category: cat, Message: msg, Ref: ref})
	}
	if doc == nil {
		add("missing-doc", "declaration has no documentation comment", "")
		return
	}
	text := doc.Text()
	want := name
	if pkg {
		want = "Package"
		if name == "main" {
			want = "Command"
		}
	}
	first := ""
	if f := strings.Fields(text); len(f) > 0 {
		first = strings.TrimRight(f[0], ",:;")
	}
	if first != want {
		add("doc-prefix", "documentation comment must start with \""+want+"\"", "")
	}

	paras := traceParagraphs(text)
	needKey := "Implements"
	if s.test {
		needKey = "Verifies"
	}
	if len(paras[needKey]) == 0 {
		add("missing-traceability", "missing \""+needKey+":\" paragraph", "")
	}
	for key, refs := range paras {
		for _, ref := range refs {
			s.checkRef(add, key, ref)
		}
	}
}

// checkRef validates one reference and records its usage.
//
// Implements: J-01@1/FR-13, J-01@1/FR-15
//
// Follows: ADR-04@1
func (s *scanner) checkRef(add func(cat, msg, ref string), key, ref string) {
	var kind string
	switch {
	case adrRefRE.MatchString(ref):
		kind = "ADR"
	case refRE.MatchString(ref):
		kind = refRE.FindStringSubmatch(ref)[1]
	default:
		add("invalid-reference", "malformed reference", ref)
		return
	}
	allowed := map[string][]string{
		"Implements": {"FR", "NFR", "CON"},
		"Satisfies":  {"AC"},
		"Follows":    {"ADR"},
		"Verifies":   {"FR", "NFR", "CON", "AC"},
	}[key]
	ok := false
	for _, a := range allowed {
		ok = ok || a == kind
	}
	if !ok {
		add("wrong-reference-kind", key+" cannot reference a "+kind, ref)
		return
	}
	if !s.idx.ids[ref] {
		add("unresolved-reference", "reference does not resolve to an existing specification or decision", ref)
		return
	}
	switch key {
	case "Implements":
		s.use.implements[ref] = true
	case "Verifies":
		s.use.verifies[ref] = true
	}
}

// traceParagraphs extracts the references of the Implements, Satisfies,
// Follows and Verifies paragraphs from a documentation comment text.
//
// Implements: J-01@1/FR-13
//
// Follows: ADR-04@1
func traceParagraphs(text string) map[string][]string {
	out := map[string][]string{}
	for _, para := range strings.Split(text, "\n\n") {
		para = strings.Join(strings.Fields(para), " ")
		for _, key := range []string{"Implements", "Satisfies", "Follows", "Verifies"} {
			if rest, ok := strings.CutPrefix(para, key+":"); ok {
				for _, r := range strings.Split(rest, ",") {
					if r = strings.TrimSpace(r); r != "" {
						out[key] = append(out[key], strings.TrimRight(r, "."))
					}
				}
			}
		}
	}
	return out
}
