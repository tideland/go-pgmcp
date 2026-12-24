package tools_test

import (
	"context"
	"encoding/json"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"tideland.dev/go/pgmcp/internal/catalog"
	"tideland.dev/go/pgmcp/internal/mcp"
	"tideland.dev/go/pgmcp/internal/resources"
	"tideland.dev/go/pgmcp/internal/tools"
)

// fakeCatalog is a catalog.Reader with canned results that records the
// last request.
//
// Verifies: J-04@1/NFR-03
type fakeCatalog struct {
	catalog.Reader
	last catalog.Request
	err  error
}

// Tables records req and returns two tables.
//
// Verifies: J-04@1/NFR-03
func (f *fakeCatalog) Tables(_ context.Context, req catalog.Request) (catalog.Page[catalog.Relation], error) {
	f.last = req
	if f.err != nil {
		return catalog.Page[catalog.Relation]{}, f.err
	}
	return catalog.Page[catalog.Relation]{
		Items:      []catalog.Relation{{Schema: "app", Name: "a", Kind: "table"}},
		NextCursor: "next",
	}, nil
}

// Describe returns a table or not found.
//
// Verifies: J-04@1/NFR-03
func (f *fakeCatalog) Describe(_ context.Context, schema, table string) (catalog.Description, error) {
	if table != "a" {
		return catalog.Description{}, catalog.ErrNotFound
	}
	return catalog.Description{Schema: schema, Name: table, Kind: "table", Columns: []catalog.Column{{Name: "id", Position: 1, Type: "integer", NotNull: true}}}, nil
}

// Indexes returns an empty page.
//
// Verifies: J-04@1/NFR-03
func (f *fakeCatalog) Indexes(context.Context, catalog.Request) (catalog.Page[catalog.Index], error) {
	return catalog.Page[catalog.Index]{Items: []catalog.Index{}}, nil
}

// Constraints returns an empty page.
//
// Verifies: J-04@1/NFR-03
func (f *fakeCatalog) Constraints(context.Context, catalog.Request) (catalog.Page[catalog.Constraint], error) {
	return catalog.Page[catalog.Constraint]{Items: []catalog.Constraint{}}, nil
}

// Schemas returns one schema.
//
// Verifies: J-04@1/NFR-03
func (f *fakeCatalog) Schemas(context.Context, catalog.Request) (catalog.Page[catalog.Schema], error) {
	return catalog.Page[catalog.Schema]{Items: []catalog.Schema{{Name: "app"}}}, nil
}

// Views returns an empty page.
//
// Verifies: J-04@1/NFR-03
func (f *fakeCatalog) Views(context.Context, catalog.Request) (catalog.Page[catalog.Relation], error) {
	return catalog.Page[catalog.Relation]{Items: []catalog.Relation{}}, nil
}

// connectDiscovery starts a server with the discovery tools and resources
// on the fake catalog.
//
// Verifies: J-04@1/NFR-03
func connectDiscovery(t *testing.T, cat catalog.Reader) *sdk.ClientSession {
	t.Helper()
	srv := mcp.New("v1", slog.New(slog.NewTextHandler(io.Discard, nil)))
	tools.RegisterDiscovery(srv, cat, tools.PageOptions{Default: 5, Max: 10}, nil)
	resources.Register(srv, cat, 5)
	ctx, cancel := context.WithCancel(context.Background())
	st, ct := sdk.NewInMemoryTransports()
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx, st) }()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "t", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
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

// TestDiscoveryTools verifies the tool set and its read-only metadata.
//
// Verifies: J-04@1/FR-01, J-04@1/FR-09, J-04@1/AC-01
func TestDiscoveryTools(t *testing.T) {
	cs := connectDiscovery(t, &fakeCatalog{})
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"list_schemas": true, "list_tables": true, "list_views": true, "describe_table": true,
		"list_indexes": true, "list_constraints": true, "list_functions": true, "list_sequences": true, "list_extensions": true}
	for _, tl := range res.Tools {
		if !want[tl.Name] {
			t.Errorf("unexpected tool %s", tl.Name)
		}
		delete(want, tl.Name)
		a := tl.Annotations
		if tl.Description == "" || tl.OutputSchema == nil || a == nil || !a.ReadOnlyHint || !a.IdempotentHint ||
			a.DestructiveHint == nil || *a.DestructiveHint || a.OpenWorldHint == nil || *a.OpenWorldHint {
			t.Errorf("%s: incomplete or non read-only metadata", tl.Name)
		}
	}
	if len(want) > 0 {
		t.Errorf("missing tools: %v", want)
	}
}

// callText calls a tool and returns the result and its text.
//
// Verifies: J-04@1/NFR-03
func callText(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) (*sdk.CallToolResult, string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	text := ""
	for _, c := range res.Content {
		if tc, ok := c.(*sdk.TextContent); ok {
			text += tc.Text
		}
	}
	return res, text
}

// TestPageArguments verifies defaults, limits and error reporting of list
// tools.
//
// Verifies: J-04@1/FR-04, J-04@1/FR-06, J-04@1/FR-14, J-04@1/AC-03, J-04@1/AC-04
func TestPageArguments(t *testing.T) {
	f := &fakeCatalog{}
	cs := connectDiscovery(t, f)

	res, _ := callText(t, cs, "list_tables", map[string]any{"schema": "app", "include_system": true, "cursor": "c"})
	if res.IsError || f.last.Limit != 5 || f.last.Schema != "app" || !f.last.IncludeSystem || f.last.Cursor != "c" {
		t.Errorf("default call: err=%v last=%+v", res.IsError, f.last)
	}
	raw, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(raw), `"next_cursor":"next"`) {
		t.Errorf("result = %s", raw)
	}
	if res, _ := callText(t, cs, "list_tables", map[string]any{"limit": 10}); res.IsError || f.last.Limit != 10 {
		t.Errorf("limit 10: %+v", f.last)
	}
	for _, limit := range []int{11, -1} {
		res, text := callText(t, cs, "list_tables", map[string]any{"limit": limit})
		if !res.IsError || !strings.HasPrefix(text, "invalid arguments") {
			t.Errorf("limit %d: %v %q", limit, res.IsError, text)
		}
	}

	f.err = catalog.ErrInvalidCursor
	if res, text := callText(t, cs, "list_tables", nil); !res.IsError || !strings.HasPrefix(text, "invalid arguments") {
		t.Errorf("cursor: %v %q", res.IsError, text)
	}
	f.err = io.ErrUnexpectedEOF
	if res, text := callText(t, cs, "list_tables", nil); !res.IsError || strings.Contains(text, "EOF") {
		t.Errorf("internal error leaked: %v %q", res.IsError, text)
	}

	res, text := callText(t, cs, "describe_table", map[string]any{"schema": "app", "table": "missing"})
	if !res.IsError || !strings.HasPrefix(text, "not found") {
		t.Errorf("missing: %v %q", res.IsError, text)
	}
	if res, _ := callText(t, cs, "describe_table", map[string]any{"schema": "app", "table": "a"}); res.IsError {
		t.Error("describe failed")
	}
}

// TestResources verifies capabilities-independent resource reading and
// the not-found protocol error.
//
// Verifies: J-04@1/FR-07, J-04@1/AC-05
func TestResources(t *testing.T) {
	cs := connectDiscovery(t, &fakeCatalog{})
	ctx := context.Background()
	for uri, want := range map[string]string{
		"pgmcp://schemas":                `"name":"app"`,
		"pgmcp://schemas/app":            `"tables"`,
		"pgmcp://schemas/app/tables/a":   `"columns"`,
		"pgmcp://schemas/ap%70/tables/a": `"indexes"`,
	} {
		res, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: uri})
		if err != nil || len(res.Contents) != 1 || res.Contents[0].MIMEType != "application/json" ||
			!strings.Contains(res.Contents[0].Text, want) {
			t.Errorf("%s: %v %+v", uri, err, res)
		}
	}
	for _, uri := range []string{"pgmcp://schemas/other", "pgmcp://schemas/app/tables/missing", "pgmcp://schemas/app/views/a"} {
		if _, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: uri}); err == nil {
			t.Errorf("%s: want error", uri)
		}
	}
	lr, err := cs.ListResourceTemplates(ctx, nil)
	if err != nil || len(lr.ResourceTemplates) != 2 {
		t.Errorf("templates = %v, %v", lr, err)
	}
}

// TestNoPostgresImport verifies that discovery code depends on the catalog
// interface only and never imports the PostgreSQL layer.
//
// Verifies: J-04@1/FR-12, J-04@1/AC-07
func TestNoPostgresImport(t *testing.T) {
	for _, dir := range []string{".", "../resources", "../catalog", "../mcp"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("glob %s: %v, %v", dir, files, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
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
}
