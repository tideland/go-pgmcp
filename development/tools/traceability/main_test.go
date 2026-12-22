package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunExitCodes verifies the exit statuses and report output of the
// tool for a failing and a missing repository.
//
// Verifies: J-01@1/FR-14, J-01@1/FR-15, J-01@1/AC-07, J-01@1/AC-09
func TestRunExitCodes(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"-root", root, "-report"}, &stdout, &stderr); code != 1 {
		t.Errorf("code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "REQUIREMENT") || !strings.Contains(stderr.String(), "violation(s)") {
		t.Errorf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-bogus"}, &stdout, &stderr); code != 2 {
		t.Errorf("bad flag: code = %d, want 2", code)
	}
	if code := run([]string{"-root", filepath.Join(root, "a.go", "x")}, &stdout, &stderr); code != 2 {
		t.Errorf("unreadable root: code = %d, want 2", code)
	}
}
