package tools

import (
	"context"
	"errors"
	"fmt"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"tideland.dev/go/pgmcp/internal/catalog"
	"tideland.dev/go/pgmcp/internal/mcp"
)

// PageOptions are the configured page sizes of discovery lists.
//
// Implements: J-04@1/FR-04, J-04@1/FR-14
//
// Follows: ADR-17@1
type PageOptions struct {
	Default int
	Max     int
}

// listInput is the argument set shared by the list tools.
//
// Implements: J-04@1/FR-03, J-04@1/FR-04
//
// Follows: ADR-16@1, ADR-17@1
type listInput struct {
	Schema        string `json:"schema,omitempty" jsonschema:"restrict the list to this schema"`
	IncludeSystem bool   `json:"include_system,omitempty" jsonschema:"include system schemas such as pg_catalog and information_schema"`
	Limit         int    `json:"limit,omitempty" jsonschema:"maximum number of items; the server default applies if omitted"`
	Cursor        string `json:"cursor,omitempty" jsonschema:"opaque next_cursor of a previous result of the same call"`
}

// schemaListInput is the argument set of list_schemas and list_extensions.
//
// Implements: J-04@1/FR-03, J-04@1/FR-04
//
// Follows: ADR-16@1, ADR-17@1
type schemaListInput struct {
	IncludeSystem bool   `json:"include_system,omitempty" jsonschema:"include system schemas such as pg_catalog and information_schema"`
	Limit         int    `json:"limit,omitempty" jsonschema:"maximum number of items; the server default applies if omitted"`
	Cursor        string `json:"cursor,omitempty" jsonschema:"opaque next_cursor of a previous result of the same call"`
}

// tableInput addresses a table or view.
//
// Implements: J-04@1/FR-05, J-04@1/FR-06
//
// Follows: ADR-16@1
type tableInput struct {
	Schema string `json:"schema" jsonschema:"schema of the table or view"`
	Table  string `json:"table" jsonschema:"name of the table or view"`
}

// tableListInput addresses the indexes or constraints of a table.
//
// Implements: J-04@1/FR-04, J-04@1/FR-06
//
// Follows: ADR-16@1, ADR-17@1
type tableListInput struct {
	Schema string `json:"schema" jsonschema:"schema of the table"`
	Table  string `json:"table" jsonschema:"name of the table"`
	Limit  int    `json:"limit,omitempty" jsonschema:"maximum number of items; the server default applies if omitted"`
	Cursor string `json:"cursor,omitempty" jsonschema:"opaque next_cursor of a previous result of the same call"`
}

// readOnlyTool creates the definition of a read-only tool.
//
// Implements: J-04@1/FR-01, J-04@1/FR-09
//
// Satisfies: J-04@1/AC-01
//
// Follows: ADR-16@1
func readOnlyTool(name, title, description string) *sdk.Tool {
	f := false
	return &sdk.Tool{
		Name:        name,
		Description: description,
		Annotations: &sdk.ToolAnnotations{
			Title:           title,
			ReadOnlyHint:    true,
			DestructiveHint: &f,
			IdempotentHint:  true,
			OpenWorldHint:   &f,
		},
	}
}

// RegisterDiscovery adds the discovery tools to the server.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04, J-04@1/FR-05, J-04@1/FR-06, J-04@1/FR-09, J-04@1/FR-10
//
// Satisfies: J-04@1/AC-01, J-04@1/AC-02, J-04@1/AC-03, J-04@1/AC-04
//
// Follows: ADR-16@1, ADR-17@1
func RegisterDiscovery(s *mcp.Server, cat catalog.Reader, opts PageOptions, classify Classifier) {
	srv := s.SDK()
	pageReq := func(limit int, cursor string) (catalog.Request, error) {
		switch {
		case limit < 0:
			return catalog.Request{}, errors.New("limit must not be negative")
		case limit > opts.Max:
			return catalog.Request{}, fmt.Errorf("limit exceeds the maximum of %d", opts.Max)
		case limit == 0:
			limit = opts.Default
		}
		return catalog.Request{Limit: limit, Cursor: cursor}, nil
	}

	listTool(srv, readOnlyTool("list_schemas", "List schemas",
		"List the schemas of the connected database that the user can access. System schemas are hidden unless include_system is true. Results are paginated: pass next_cursor as cursor to continue."),
		classify, func(ctx context.Context, in schemaListInput) (catalog.Page[catalog.Schema], error) {
			req, err := pageReq(in.Limit, in.Cursor)
			if err != nil {
				return catalog.Page[catalog.Schema]{}, invalid(err)
			}
			req.IncludeSystem = in.IncludeSystem
			return cat.Schemas(ctx, req)
		})
	for _, r := range []struct {
		name, title, desc string
		fn                func(context.Context, catalog.Request) (catalog.Page[catalog.Relation], error)
	}{
		{"list_tables", "List tables", "List tables, partitioned tables and foreign tables the user can access, optionally of one schema. Results are paginated: pass next_cursor as cursor to continue.", cat.Tables},
		{"list_views", "List views", "List views and materialized views the user can access, optionally of one schema. Results are paginated: pass next_cursor as cursor to continue.", cat.Views},
	} {
		fn := r.fn
		listTool(srv, readOnlyTool(r.name, r.title, r.desc), classify,
			func(ctx context.Context, in listInput) (catalog.Page[catalog.Relation], error) {
				req, err := pageReq(in.Limit, in.Cursor)
				if err != nil {
					return catalog.Page[catalog.Relation]{}, invalid(err)
				}
				req.Schema, req.IncludeSystem = in.Schema, in.IncludeSystem
				return fn(ctx, req)
			})
	}
	listTool(srv, readOnlyTool("list_functions", "List functions",
		"List the functions, procedures and aggregates the user may execute, with argument and result types but without bodies. Results are paginated: pass next_cursor as cursor to continue."),
		classify, func(ctx context.Context, in listInput) (catalog.Page[catalog.Function], error) {
			req, err := pageReq(in.Limit, in.Cursor)
			if err != nil {
				return catalog.Page[catalog.Function]{}, invalid(err)
			}
			req.Schema, req.IncludeSystem = in.Schema, in.IncludeSystem
			return cat.Functions(ctx, req)
		})
	listTool(srv, readOnlyTool("list_sequences", "List sequences",
		"List the sequences the user can access, optionally of one schema. Results are paginated: pass next_cursor as cursor to continue."),
		classify, func(ctx context.Context, in listInput) (catalog.Page[catalog.Sequence], error) {
			req, err := pageReq(in.Limit, in.Cursor)
			if err != nil {
				return catalog.Page[catalog.Sequence]{}, invalid(err)
			}
			req.Schema, req.IncludeSystem = in.Schema, in.IncludeSystem
			return cat.Sequences(ctx, req)
		})
	listTool(srv, readOnlyTool("list_extensions", "List extensions",
		"List the installed extensions. Results are paginated: pass next_cursor as cursor to continue."),
		classify, func(ctx context.Context, in schemaListInput) (catalog.Page[catalog.Extension], error) {
			req, err := pageReq(in.Limit, in.Cursor)
			if err != nil {
				return catalog.Page[catalog.Extension]{}, invalid(err)
			}
			req.IncludeSystem = in.IncludeSystem
			return cat.Extensions(ctx, req)
		})
	for _, r := range []struct {
		name, title, desc string
		indexes           bool
	}{
		{"list_indexes", "List indexes", "List the indexes of a table. Results are paginated: pass next_cursor as cursor to continue.", true},
		{"list_constraints", "List constraints", "List the constraints of a table: primary and foreign keys, unique, check and exclusion constraints. Results are paginated: pass next_cursor as cursor to continue.", false},
	} {
		indexes := r.indexes
		if indexes {
			listTool(srv, readOnlyTool(r.name, r.title, r.desc), classify,
				func(ctx context.Context, in tableListInput) (catalog.Page[catalog.Index], error) {
					req, err := tablePage(pageReq, in)
					if err != nil {
						return catalog.Page[catalog.Index]{}, err
					}
					return cat.Indexes(ctx, req)
				})
			continue
		}
		listTool(srv, readOnlyTool(r.name, r.title, r.desc), classify,
			func(ctx context.Context, in tableListInput) (catalog.Page[catalog.Constraint], error) {
				req, err := tablePage(pageReq, in)
				if err != nil {
					return catalog.Page[catalog.Constraint]{}, err
				}
				return cat.Constraints(ctx, req)
			})
	}

	sdk.AddTool(srv, readOnlyTool("describe_table", "Describe table or view",
		"Describe a table or view: kind, comment and all columns with type, nullability, default, identity, generated flag and comment."),
		func(ctx context.Context, _ *sdk.CallToolRequest, in tableInput) (*sdk.CallToolResult, catalog.Description, error) {
			d, err := cat.Describe(ctx, in.Schema, in.Table)
			if err != nil {
				return discoveryFailure(err, classify), catalog.Description{}, nil
			}
			return nil, d, nil
		})
}

// tablePage builds the request of a table-scoped list.
//
// Implements: J-04@1/FR-04, J-04@1/FR-06
//
// Follows: ADR-17@1
func tablePage(pageReq func(int, string) (catalog.Request, error), in tableListInput) (catalog.Request, error) {
	req, err := pageReq(in.Limit, in.Cursor)
	if err != nil {
		return req, invalid(err)
	}
	req.Schema, req.Table = in.Schema, in.Table
	return req, nil
}

// listTool registers a list tool whose handler returns a page.
//
// Implements: J-04@1/FR-01, J-04@1/FR-10
//
// Follows: ADR-16@1
func listTool[In, Item any](srv *sdk.Server, tool *sdk.Tool, classify Classifier, fn func(context.Context, In) (catalog.Page[Item], error)) {
	sdk.AddTool(srv, tool, func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, catalog.Page[Item], error) {
		page, err := fn(ctx, in)
		if err != nil {
			return discoveryFailure(err, classify), catalog.Page[Item]{}, nil
		}
		return nil, page, nil
	})
}

// invalidArguments marks an error caused by the arguments of a call.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
type invalidArguments struct{ err error }

// Error implements error.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
func (e invalidArguments) Error() string { return e.err.Error() }

// Unwrap returns the cause.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
func (e invalidArguments) Unwrap() error { return e.err }

// invalid wraps err as invalid arguments.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
func invalid(err error) error { return invalidArguments{err} }

// discoveryFailure converts an error of a discovery call into a tool result
// with isError set. Argument problems and missing objects are reported
// with their own message; everything else names only the failure class.
//
// Implements: J-04@1/FR-04, J-04@1/FR-06, J-04@1/FR-10
//
// Satisfies: J-04@1/AC-03, J-04@1/AC-04, J-04@1/AC-06
//
// Follows: ADR-16@1, ADR-17@1
func discoveryFailure(err error, classify Classifier) *sdk.CallToolResult {
	var ia invalidArguments
	msg := ""
	switch {
	case errors.As(err, &ia), errors.Is(err, catalog.ErrInvalidCursor), errors.Is(err, catalog.ErrInvalidLimit):
		msg = "invalid arguments: " + err.Error()
	case errors.Is(err, catalog.ErrNotFound):
		msg = "not found: no accessible table or view with that name"
	default:
		return failure(err, classify)
	}
	return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{&sdk.TextContent{Text: msg}}}
}
