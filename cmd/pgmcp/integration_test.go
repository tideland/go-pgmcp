//go:build integration

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// serverEnv writes a minimal configuration and returns its path and the
// environment of the server process. It skips the test without
// PGMCP_TEST_DSN.
//
// Verifies: J-03@1/NFR-03
func serverEnv(t *testing.T) (string, []string) {
	t.Helper()
	dsn := os.Getenv("PGMCP_TEST_DSN")
	if dsn == "" {
		t.Skip("PGMCP_TEST_DSN not set")
	}
	path := filepath.Join(t.TempDir(), "pgmcp.toml")
	if err := os.WriteFile(path, []byte("[log]\nlevel = \"debug\"\n[database]\nsslmode = \"prefer\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, []string{"DATABASE_URL=" + dsn}
}

// TestIntegrationStdout verifies the lifecycle of the built server against
// PostgreSQL: it answers a scripted session, writes protocol messages only
// to standard output, logs to standard error and exits 0 when its input
// is closed.
//
// Verifies: J-03@1/FR-01, J-03@1/FR-02, J-03@1/FR-06, J-03@1/FR-11, J-03@1/AC-01, J-03@1/AC-02, J-03@1/AC-05
func TestIntegrationStdout(t *testing.T) {
	cfg, env := serverEnv(t)
	cmd := exec.Command(buildBinary(t, ""), "--config", cfg)
	cmd.Env = env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	script := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"server_info","arguments":{}}}`,
	}
	for _, l := range script {
		if _, err := io.WriteString(in, l+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	sc := bufio.NewScanner(out)
	var result string
	for sc.Scan() {
		var m struct {
			JSONRPC string `json:"jsonrpc"`
			ID      int    `json:"id"`
		}
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil || m.JSONRPC != "2.0" {
			t.Fatalf("stdout line is no protocol message: %q", sc.Text())
		}
		if m.ID == 2 {
			result = sc.Text()
			break
		}
	}
	in.Close()
	for sc.Scan() {
		var m struct {
			JSONRPC string `json:"jsonrpc"`
		}
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil || m.JSONRPC != "2.0" {
			t.Errorf("stdout line is no protocol message: %q", sc.Text())
		}
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("server exit: %v\nstderr: %s", err, stderr.String())
	}
	for _, want := range []string{`"postgresql_version"`, `"read_only":true`, `"pgmcp_version":"dev"`} {
		if !strings.Contains(result, want) {
			t.Errorf("result lacks %s: %s", want, result)
		}
	}
	if !strings.Contains(stderr.String(), "server starting") || strings.Contains(stderr.String(), "pw-test-only") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

// TestIntegrationClient verifies the built server with the SDK client over
// a command transport for both protocol generations.
//
// Verifies: J-03@1/FR-03, J-03@1/FR-05, J-03@1/FR-06, J-03@1/AC-03, J-03@1/AC-05, J-04@1/FR-01, J-04@1/FR-07, J-04@1/AC-01
func TestIntegrationClient(t *testing.T) {
	cfg, env := serverEnv(t)
	bin := buildBinary(t, "")
	for _, proto := range []string{"2026-07-28", "2025-11-25"} {
		t.Run(proto, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd := exec.Command(bin, "--config", cfg)
			cmd.Env = env
			client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "0"}, nil)
			cs, err := client.Connect(ctx, &sdk.CommandTransport{Command: cmd}, &sdk.ClientSessionOptions{ProtocolVersion: proto})
			if err != nil {
				t.Fatal(err)
			}
			defer cs.Close()
			tl, err := cs.ListTools(ctx, nil)
			if err != nil || len(tl.Tools) != 10 {
				t.Fatalf("tools: %v, %+v", err, tl)
			}
			sc, err := cs.CallTool(ctx, &sdk.CallToolParams{Name: "list_schemas", Arguments: map[string]any{"limit": 1}})
			if err != nil || sc.IsError {
				t.Fatalf("list_schemas: %v, %+v", err, sc)
			}
			rr, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: "pgmcp://schemas"})
			if err != nil || len(rr.Contents) != 1 || !strings.Contains(rr.Contents[0].Text, `"items"`) {
				t.Fatalf("resource: %v, %+v", err, rr)
			}
			res, err := cs.CallTool(ctx, &sdk.CallToolParams{Name: "server_info"})
			if err != nil || res.IsError {
				t.Fatalf("call: %v, %+v", err, res)
			}
			raw, _ := json.Marshal(res.StructuredContent)
			if !strings.Contains(string(raw), `"read_only":true`) {
				t.Errorf("structured content = %s", raw)
			}
		})
	}
}
