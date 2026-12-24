package tools_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"tideland.dev/go/pgmcp/internal/mcp"
	"tideland.dev/go/pgmcp/internal/tools"
)

// fakeHealth is a configurable Health provider.
//
// Verifies: J-03@1/NFR-03
type fakeHealth struct {
	info tools.Info
	err  error
	// ctxs receives the context of every call.
	ctxs chan context.Context
}

// Health returns the configured result and records the context.
//
// Verifies: J-03@1/NFR-03
func (f *fakeHealth) Health(ctx context.Context) (tools.Info, error) {
	if f.ctxs != nil {
		f.ctxs <- ctx
		<-ctx.Done()
		return tools.Info{}, ctx.Err()
	}
	return f.info, f.err
}

// connect starts a server with the fake provider and returns a client
// session. protocol selects the client's protocol version.
//
// Verifies: J-03@1/AC-03
func connect(t *testing.T, h tools.Health, protocol string) *sdk.ClientSession {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := mcp.New("v1.2.3", logger)
	tools.Register(srv, "v1.2.3", h, func(err error) string {
		if strings.Contains(err.Error(), "auth") {
			return "authentication"
		}
		return ""
	})
	ctx, cancel := context.WithCancel(context.Background())
	st, ct := sdk.NewInMemoryTransports()
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx, st) }()
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "0"}, nil)
	var opts *sdk.ClientSessionOptions
	if protocol != "" {
		opts = &sdk.ClientSessionOptions{ProtocolVersion: protocol}
	}
	cs, err := client.Connect(ctx, ct, opts)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		cs.Close()
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("server did not stop")
		}
	})
	return cs
}

// goodInfo is a healthy server description.
//
// Verifies: J-03@1/FR-06
var goodInfo = tools.Info{Version: "16.4", VersionNum: 160004, Database: "app", User: "reader", TLS: true}

// TestNegotiation verifies identity and capabilities for both protocol
// generations.
//
// Verifies: J-03@1/FR-03, J-03@1/FR-04, J-03@1/AC-03, J-04@1/FR-08
func TestNegotiation(t *testing.T) {
	for _, proto := range []string{"2026-07-28", "2025-11-25"} {
		t.Run(proto, func(t *testing.T) {
			cs := connect(t, &fakeHealth{info: goodInfo}, proto)
			res := cs.InitializeResult()
			if res.ServerInfo.Name != "pgmcp" || res.ServerInfo.Version != "v1.2.3" {
				t.Errorf("server info = %+v", res.ServerInfo)
			}
			c := res.Capabilities
			if c.Tools == nil || c.Resources == nil || c.Prompts != nil || c.Logging != nil || c.Completions != nil {
				t.Errorf("capabilities = %+v, want tools and resources only", c)
			}
			if c.Tools.ListChanged || c.Resources.ListChanged || c.Resources.Subscribe {
				t.Errorf("capabilities = %+v, want no listChanged or subscribe", c)
			}
		})
	}
}

// TestListTools verifies that only server_info is offered with complete
// metadata.
//
// Verifies: J-03@1/FR-05, J-03@1/FR-07, J-03@1/AC-04
func TestListTools(t *testing.T) {
	cs := connect(t, &fakeHealth{info: goodInfo}, "")
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) != 1 || res.Tools[0].Name != "server_info" {
		t.Fatalf("tools = %+v", res.Tools)
	}
	tl := res.Tools[0]
	a := tl.Annotations
	if tl.Description == "" || tl.InputSchema == nil || tl.OutputSchema == nil || a == nil {
		t.Fatalf("incomplete metadata: %+v", tl)
	}
	if !a.ReadOnlyHint || !a.IdempotentHint || a.DestructiveHint == nil || *a.DestructiveHint ||
		a.OpenWorldHint == nil || *a.OpenWorldHint {
		t.Errorf("annotations = %+v", a)
	}
}

// TestServerInfo verifies the structured result and its content.
//
// Verifies: J-03@1/FR-06, J-03@1/AC-05
func TestServerInfo(t *testing.T) {
	cs := connect(t, &fakeHealth{info: goodInfo}, "")
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "server_info"})
	if err != nil || res.IsError {
		t.Fatalf("call: %v, %+v", err, res)
	}
	raw, _ := json.Marshal(res.StructuredContent)
	var got tools.ServerInfoOutput
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	want := tools.ServerInfoOutput{
		PgMCPVersion: "v1.2.3", PostgreSQLVersion: "16.4", PostgreSQLVersionNum: 160004,
		Database: "app", User: "reader", TLS: true, ReadOnly: true,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)
	if len(fields) != 7 {
		t.Errorf("fields = %v, want exactly the documented seven", fields)
	}
}

// TestErrors verifies tool failures and the rejection of unknown tools and
// invalid arguments as produced by the SDK.
//
// Verifies: J-03@1/FR-08, J-03@1/AC-06
func TestErrors(t *testing.T) {
	cs := connect(t, &fakeHealth{err: errors.New("auth failed for password=pw-sentinel")}, "")
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "server_info"})
	if err != nil || !res.IsError {
		t.Fatalf("want isError result, got %v, %+v", err, res)
	}
	text := res.Content[0].(*sdk.TextContent).Text
	if !strings.Contains(text, "authentication") || strings.Contains(text, "pw-sentinel") {
		t.Errorf("message = %q", text)
	}

	if _, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "nope"}); err == nil {
		t.Error("unknown tool must be a protocol error")
	}
	// The SDK reports argument validation failures as isError results.
	res, err = cs.CallTool(context.Background(), &sdk.CallToolParams{
		Name: "server_info", Arguments: map[string]any{"x": 1},
	})
	if err == nil && (res == nil || !res.IsError) {
		t.Errorf("invalid arguments must be rejected, got %+v", res)
	}
}

// TestCancellation verifies that a cancelled request cancels the provider
// context.
//
// Verifies: J-03@1/FR-09, J-03@1/NFR-05, J-03@1/AC-07
func TestCancellation(t *testing.T) {
	h := &fakeHealth{ctxs: make(chan context.Context, 1)}
	cs := connect(t, h, "")
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() {
		_, err := cs.CallTool(ctx, &sdk.CallToolParams{Name: "server_info"})
		errc <- err
	}()
	var pctx context.Context
	select {
	case pctx = <-h.ctxs:
	case <-time.After(5 * time.Second):
		t.Fatal("provider not called")
	}
	cancel()
	select {
	case <-pctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("provider context not cancelled")
	}
	if err := <-errc; err == nil {
		t.Error("cancelled call returned no error")
	}
}
