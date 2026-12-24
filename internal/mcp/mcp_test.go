package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// quiet returns a logger that discards everything.
//
// Verifies: J-03@1/NFR-03
func quiet() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// TestNoPostgresImport verifies the package boundary of internal/mcp.
//
// Verifies: J-03@1/FR-10, J-03@1/AC-08
func TestNoPostgresImport(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob: %v, %v", files, err)
	}
	for _, f := range files {
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range af.Imports {
			if strings.Contains(imp.Path.Value, "internal/postgres") {
				t.Errorf("%s imports %s", f, imp.Path.Value)
			}
		}
	}
}

// TestRunStdio verifies that the server answers on the output stream with
// protocol messages only and stops when the input ends.
//
// Verifies: J-03@1/FR-01, J-03@1/FR-02, J-03@1/AC-01, J-03@1/AC-02
func TestRunStdio(t *testing.T) {
	const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}` + "\n"
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- New("v0", quiet()).RunStdio(context.Background(), inR, outW) }()

	if _, err := io.WriteString(inW, initialize); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(outR).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	var m struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
	}
	if err := json.Unmarshal(line, &m); err != nil || m.JSONRPC != "2.0" || m.ID != 1 {
		t.Errorf("stdout line is no protocol response: %q", line)
	}

	inW.Close()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, io.EOF) {
			t.Fatalf("RunStdio: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("RunStdio did not end with its input")
	}
}

// TestRunCancel verifies that cancelling the context ends Run promptly
// while the input stays open.
//
// Verifies: J-03@1/FR-09, J-03@1/AC-07
func TestRunCancel(t *testing.T) {
	pr, pw := io.Pipe()
	defer pw.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- New("v0", quiet()).RunStdio(ctx, pr, io.Discard) }()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after cancellation")
	}
}
