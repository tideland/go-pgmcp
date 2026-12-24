// Package resources exposes the database structure as MCP resources.
//
// The resources are static: one fixed resource for the schemas and two URI
// templates for a schema and a table. Content is JSON and equals the
// results of the corresponding discovery tools, first page only; further
// pages are fetched through the tools.
//
// Implements: J-04@1/FR-07, J-04@1/FR-08
//
// Follows: ADR-18@1
package resources

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"tideland.dev/go/pgmcp/internal/catalog"
	"tideland.dev/go/pgmcp/internal/mcp"
)

// SchemasURI is the URI of the schemas resource.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
const SchemasURI = "pgmcp://schemas"

// schemaTemplate is the URI template of a schema.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
const schemaTemplate = "pgmcp://schemas/{schema}"

// tableTemplate is the URI template of a table or view.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
const tableTemplate = "pgmcp://schemas/{schema}/tables/{table}"

// schemasPrefix is the URI prefix of schema paths.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
const schemasPrefix = SchemasURI + "/"

// mimeType is the media type of all resources.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
const mimeType = "application/json"

// tablesSegment is the path segment between schema and table.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
const tablesSegment = "tables"

// Register adds the discovery resources. pageSize is the size of the first
// pages included in them.
//
// Implements: J-04@1/FR-07, J-04@1/FR-08
//
// Satisfies: J-04@1/AC-05
//
// Follows: ADR-18@1
func Register(s *mcp.Server, cat catalog.Reader, pageSize int) {
	h := &handler{cat: cat, size: pageSize}
	srv := s.SDK()
	srv.AddResource(&sdk.Resource{
		Name: "schemas", Title: "Schemas", MIMEType: mimeType, URI: SchemasURI,
		Description: "Accessible schemas of the connected database.",
	}, h.schemas)
	srv.AddResourceTemplate(&sdk.ResourceTemplate{
		Name: "schema", Title: "Schema", MIMEType: mimeType, URITemplate: schemaTemplate,
		Description: "Tables and views of one schema.",
	}, h.schema)
	srv.AddResourceTemplate(&sdk.ResourceTemplate{
		Name: "table", Title: "Table or view", MIMEType: mimeType, URITemplate: tableTemplate,
		Description: "Columns, indexes and constraints of one table or view.",
	}, h.table)
}

// handler serves the resources.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
type handler struct {
	cat  catalog.Reader
	size int
}

// result wraps v as JSON resource content of uri.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
func result(uri string, v any) (*sdk.ReadResourceResult, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{{URI: uri, MIMEType: mimeType, Text: string(raw)}}}, nil
}

// notFound maps a catalog not-found error to the protocol error.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
func notFound(uri string, err error) error {
	if errors.Is(err, catalog.ErrNotFound) {
		return sdk.ResourceNotFoundError(uri)
	}
	return err
}

// parts splits the path of a resource URI below pgmcp://schemas into
// unescaped segments.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
func parts(uri string) ([]string, bool) {
	rest, ok := strings.CutPrefix(uri, schemasPrefix)
	if !ok {
		return nil, false
	}
	segs := strings.Split(rest, "/")
	for i, s := range segs {
		u, err := url.PathUnescape(s)
		if err != nil || u == "" {
			return nil, false
		}
		segs[i] = u
	}
	return segs, true
}

// schemas serves pgmcp://schemas.
//
// Implements: J-04@1/FR-07
//
// Satisfies: J-04@1/AC-05
//
// Follows: ADR-18@1
func (h *handler) schemas(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
	page, err := h.cat.Schemas(ctx, catalog.Request{Limit: h.size})
	if err != nil {
		return nil, err
	}
	return result(req.Params.URI, page)
}

// schema serves pgmcp://schemas/{schema}.
//
// Implements: J-04@1/FR-07
//
// Satisfies: J-04@1/AC-05
//
// Follows: ADR-18@1
func (h *handler) schema(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
	uri := req.Params.URI
	segs, ok := parts(uri)
	if !ok || len(segs) != 1 {
		return nil, sdk.ResourceNotFoundError(uri)
	}
	schemas, err := h.cat.Schemas(ctx, catalog.Request{Limit: h.size, IncludeSystem: true})
	if err != nil {
		return nil, err
	}
	known := false
	for {
		known = containsSchema(schemas.Items, segs[0])
		if known || schemas.NextCursor == "" {
			break
		}
		schemas, err = h.cat.Schemas(ctx, catalog.Request{Limit: h.size, IncludeSystem: true, Cursor: schemas.NextCursor})
		if err != nil {
			return nil, err
		}
	}
	if !known {
		return nil, sdk.ResourceNotFoundError(uri)
	}
	r := catalog.Request{Schema: segs[0], Limit: h.size, IncludeSystem: true}
	tables, err := h.cat.Tables(ctx, r)
	if err != nil {
		return nil, err
	}
	views, err := h.cat.Views(ctx, r)
	if err != nil {
		return nil, err
	}
	return result(uri, struct {
		Schema string                         `json:"schema"`
		Tables catalog.Page[catalog.Relation] `json:"tables"`
		Views  catalog.Page[catalog.Relation] `json:"views"`
	}{segs[0], tables, views})
}

// containsSchema reports whether items holds the schema name.
//
// Implements: J-04@1/FR-07
//
// Follows: ADR-18@1
func containsSchema(items []catalog.Schema, name string) bool {
	for _, s := range items {
		if s.Name == name {
			return true
		}
	}
	return false
}

// table serves pgmcp://schemas/{schema}/tables/{table}.
//
// Implements: J-04@1/FR-07
//
// Satisfies: J-04@1/AC-05
//
// Follows: ADR-18@1
func (h *handler) table(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
	uri := req.Params.URI
	segs, ok := parts(uri)
	if !ok || len(segs) != 3 || segs[1] != tablesSegment {
		return nil, sdk.ResourceNotFoundError(uri)
	}
	d, err := h.cat.Describe(ctx, segs[0], segs[2])
	if err != nil {
		return nil, notFound(uri, err)
	}
	r := catalog.Request{Schema: segs[0], Table: segs[2], Limit: h.size}
	indexes, err := h.cat.Indexes(ctx, r)
	if err != nil {
		return nil, notFound(uri, err)
	}
	constraints, err := h.cat.Constraints(ctx, r)
	if err != nil {
		return nil, notFound(uri, err)
	}
	return result(uri, struct {
		catalog.Description
		Indexes     catalog.Page[catalog.Index]      `json:"indexes"`
		Constraints catalog.Page[catalog.Constraint] `json:"constraints"`
	}{d, indexes, constraints})
}
