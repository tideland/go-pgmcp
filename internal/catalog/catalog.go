// Package catalog reads the structure of the connected database from the
// PostgreSQL system catalogs: schemas, relations, columns, indexes,
// constraints, functions, sequences and extensions.
//
// Only objects accessible to the connected user are returned. All queries
// are fixed and parameterized and run in read-only transactions through a
// Runner. Lists are paginated with keyset cursors. Package catalog knows
// nothing about MCP.
//
// Implements: J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04, J-04@1/FR-05, J-04@1/FR-06, J-04@1/FR-11, J-04@1/NFR-01, J-04@1/NFR-04, J-04@1/NFR-05
//
// Follows: ADR-15@1, ADR-17@1
package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ErrNotFound is returned when a requested table or view does not exist or
// is not accessible.
//
// Implements: J-04@1/FR-06, J-04@1/FR-10
//
// Satisfies: J-04@1/AC-04
//
// Follows: ADR-16@1
var ErrNotFound = errors.New("not found")

// Runner runs a function in a read-only transaction; *postgres.Pool
// implements it.
//
// Implements: J-04@1/FR-11, J-04@1/FR-12
//
// Follows: ADR-15@1
type Runner interface {
	// ReadOnly runs fn in a read-only transaction.
	//
	// Implements: J-04@1/FR-11
	//
	// Follows: ADR-15@1
	ReadOnly(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error
}

// Catalog answers discovery questions.
//
// Implements: J-04@1/FR-01, J-04@1/FR-12
//
// Follows: ADR-15@1, ADR-16@1
type Catalog struct {
	runner Runner
}

// New creates a Catalog that runs its queries through r.
//
// Implements: J-04@1/FR-12
//
// Follows: ADR-15@1
func New(r Runner) *Catalog {
	return &Catalog{runner: r}
}

// Request selects and bounds the items of a list.
//
// Implements: J-04@1/FR-03, J-04@1/FR-04, J-04@1/FR-06
//
// Follows: ADR-15@1, ADR-17@1
type Request struct {
	// Schema restricts the list to one schema; for table-scoped lists it
	// is the schema of Table.
	Schema string
	// Table names the relation of index and constraint lists.
	Table string
	// IncludeSystem includes pg_catalog, information_schema and pg_toast.
	IncludeSystem bool
	// Limit is the page size; it must be at least 1.
	Limit int
	// Cursor continues a previous list.
	Cursor string
}

// Page is one page of a list.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

// Schema is a namespace.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Schema struct {
	Name    string `json:"name"`
	Comment string `json:"comment,omitempty"`
}

// Relation is a table or a view in a list.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Relation struct {
	Schema  string `json:"schema"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Comment string `json:"comment,omitempty"`
}

// Column describes a column of a table or view.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Column struct {
	Name      string `json:"name"`
	Position  int    `json:"position"`
	Type      string `json:"type"`
	NotNull   bool   `json:"not_null"`
	Default   string `json:"default,omitempty"`
	Identity  string `json:"identity,omitempty"`
	Generated bool   `json:"generated"`
	Comment   string `json:"comment,omitempty"`
}

// Description is a table or view with its columns.
//
// Implements: J-04@1/FR-05, J-04@1/FR-06
//
// Follows: ADR-16@1
type Description struct {
	Schema  string   `json:"schema"`
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Comment string   `json:"comment,omitempty"`
	Columns []Column `json:"columns"`
}

// Index describes an index of a table.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Index struct {
	Name       string   `json:"name"`
	Unique     bool     `json:"unique"`
	Primary    bool     `json:"primary"`
	Method     string   `json:"method"`
	Columns    []string `json:"columns"`
	Definition string   `json:"definition"`
}

// Constraint describes a constraint of a table.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Constraint struct {
	Name              string   `json:"name"`
	Type              string   `json:"type"`
	Columns           []string `json:"columns"`
	ReferencedSchema  string   `json:"referenced_schema,omitempty"`
	ReferencedTable   string   `json:"referenced_table,omitempty"`
	ReferencedColumns []string `json:"referenced_columns,omitempty"`
	Definition        string   `json:"definition"`
}

// Function describes a function, procedure, aggregate or window function.
// The body is never returned.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Function struct {
	Schema    string `json:"schema"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Arguments string `json:"arguments"`
	Result    string `json:"result,omitempty"`
	Comment   string `json:"comment,omitempty"`
}

// Sequence describes a sequence.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Sequence struct {
	Schema    string `json:"schema"`
	Name      string `json:"name"`
	DataType  string `json:"data_type"`
	Start     int64  `json:"start"`
	Increment int64  `json:"increment"`
	Min       int64  `json:"min"`
	Max       int64  `json:"max"`
	Cycle     bool   `json:"cycle"`
	Comment   string `json:"comment,omitempty"`
}

// Extension describes an installed extension.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
type Extension struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Schema  string `json:"schema"`
	Comment string `json:"comment,omitempty"`
}

// listSchemas and its siblings are the tool names that scope cursors.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
const listSchemas, listTables, listViews, listIndexes = "list_schemas", "list_tables", "list_views", "list_indexes"

// listConstrs and its siblings are further tool names that scope cursors.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
const listConstrs, listFunctions, listSequences, listExtensions = "list_constraints", "list_functions", "list_sequences", "list_extensions"

// relationVisible requires schema usage and any table privilege.
//
// Implements: J-04@1/FR-02, J-04@1/FR-03
//
// Satisfies: J-04@1/AC-02
//
// Follows: ADR-15@1
const relationVisible = `has_schema_privilege(n.oid, 'USAGE') AND has_table_privilege(c.oid, 'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')`

// userSchema is the system schema predicate; it uses the parameter $6.
//
// Implements: J-04@1/FR-03
//
// Satisfies: J-04@1/AC-02
//
// Follows: ADR-15@1
const userSchema = `($6::bool OR (n.nspname <> 'information_schema' AND n.nspname NOT LIKE 'pg\_%'))`

// keysetHead opens every list query. The inner query selects the sort key
// as k1, k2 and k3 followed by the item columns; the parameters are $1 (has
// cursor), $2 to $4 (cursor key), $5 (limit + 1) and query specific ones
// from $6.
//
// Implements: J-04@1/FR-04, J-04@1/NFR-05
//
// Follows: ADR-17@1
const keysetHead = `SELECT * FROM (`

// keysetTail closes a list query with the keyset condition, the ordering
// and the limit.
//
// Implements: J-04@1/FR-04, J-04@1/NFR-05
//
// Follows: ADR-17@1
const keysetTail = `) q WHERE ($1::bool IS FALSE OR (q.k1 COLLATE "C", q.k2 COLLATE "C", q.k3 COLLATE "C") > ($2::text, $3::text, $4::text))
 ORDER BY q.k1 COLLATE "C", q.k2 COLLATE "C", q.k3 COLLATE "C" LIMIT $5`

// schemasSQL lists schemas; see keysetHead for the parameter layout.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const schemasSQL = keysetHead + `SELECT n.nspname AS k1, ''::text AS k2, ''::text AS k3,
 n.nspname, COALESCE(obj_description(n.oid, 'pg_namespace'), '')
 FROM pg_namespace n
 WHERE has_schema_privilege(n.oid, 'USAGE') AND ` + userSchema + keysetTail

// relationsSQL lists tables or views; $6 is include system, $7 the schema filter, $8 the relation kinds.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const relationsSQL = keysetHead + `SELECT n.nspname AS k1, c.relname AS k2, ''::text AS k3,
 n.nspname, c.relname, c.relkind::text, COALESCE(obj_description(c.oid, 'pg_class'), '')
 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
 WHERE c.relkind::text = ANY($8::text[]) AND ` + relationVisible + ` AND ` + userSchema + `
 AND ($7::text = '' OR n.nspname = $7::text)` + keysetTail

// indexesSQL lists the indexes of a table; $6 is the schema, $7 the table.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const indexesSQL = keysetHead + `SELECT n.nspname AS k1, c.relname AS k2, ic.relname AS k3,
 ic.relname, i.indisunique, i.indisprimary, am.amname,
 ARRAY(SELECT pg_get_indexdef(i.indexrelid, k, true) FROM generate_series(1, i.indnkeyatts::int) k ORDER BY k)::text[],
 pg_get_indexdef(i.indexrelid)
 FROM pg_index i
 JOIN pg_class ic ON ic.oid = i.indexrelid
 JOIN pg_class c ON c.oid = i.indrelid
 JOIN pg_namespace n ON n.oid = c.relnamespace
 JOIN pg_am am ON am.oid = ic.relam
 WHERE n.nspname = $6::text AND c.relname = $7::text AND ` + relationVisible + keysetTail

// constraintsSQL lists the constraints of a table; $6 is the schema, $7 the table.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const constraintsSQL = keysetHead + `SELECT n.nspname AS k1, c.relname AS k2, con.conname AS k3,
 con.conname, con.contype::text,
 ARRAY(SELECT a.attname::text FROM unnest(con.conkey) WITH ORDINALITY k(attnum, ord)
  JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.attnum ORDER BY k.ord)::text[],
 COALESCE(rn.nspname, ''), COALESCE(rc.relname, ''),
 ARRAY(SELECT a.attname::text FROM unnest(con.confkey) WITH ORDINALITY k(attnum, ord)
  JOIN pg_attribute a ON a.attrelid = con.confrelid AND a.attnum = k.attnum ORDER BY k.ord)::text[],
 pg_get_constraintdef(con.oid, true)
 FROM pg_constraint con
 JOIN pg_class c ON c.oid = con.conrelid
 JOIN pg_namespace n ON n.oid = c.relnamespace
 LEFT JOIN pg_class rc ON rc.oid = con.confrelid
 LEFT JOIN pg_namespace rn ON rn.oid = rc.relnamespace
 WHERE n.nspname = $6::text AND c.relname = $7::text AND ` + relationVisible + keysetTail

// functionsSQL lists functions; $6 is include system, $7 the schema filter.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const functionsSQL = keysetHead + `SELECT n.nspname AS k1, p.proname AS k2, pg_get_function_identity_arguments(p.oid) AS k3,
 n.nspname, p.proname, p.prokind::text, pg_get_function_arguments(p.oid),
 CASE WHEN p.prokind = 'p' THEN '' ELSE pg_get_function_result(p.oid) END,
 COALESCE(obj_description(p.oid, 'pg_proc'), '')
 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
 WHERE has_schema_privilege(n.oid, 'USAGE') AND has_function_privilege(p.oid, 'EXECUTE') AND ` + userSchema + `
 AND ($7::text = '' OR n.nspname = $7::text)` + keysetTail

// sequencesSQL lists sequences; $6 is include system, $7 the schema filter.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const sequencesSQL = keysetHead + `SELECT n.nspname AS k1, c.relname AS k2, ''::text AS k3,
 n.nspname, c.relname, format_type(s.seqtypid, NULL), s.seqstart, s.seqincrement, s.seqmin, s.seqmax, s.seqcycle,
 COALESCE(obj_description(c.oid, 'pg_class'), '')
 FROM pg_sequence s JOIN pg_class c ON c.oid = s.seqrelid JOIN pg_namespace n ON n.oid = c.relnamespace
 WHERE has_schema_privilege(n.oid, 'USAGE') AND CASE WHEN c.relkind = 'S' THEN has_sequence_privilege(c.oid, 'USAGE,SELECT,UPDATE') ELSE false END AND ` + userSchema + `
 AND ($7::text = '' OR n.nspname = $7::text)` + keysetTail

// extensionsSQL lists extensions; $6 is include system.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const extensionsSQL = keysetHead + `SELECT e.extname AS k1, ''::text AS k2, ''::text AS k3,
 e.extname, e.extversion, n.nspname, COALESCE(obj_description(e.oid, 'pg_extension'), '')
 FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace
 WHERE has_schema_privilege(n.oid, 'USAGE') AND ` + userSchema + keysetTail

// relationSQL resolves an accessible table or view; $1 is the schema, $2 the table.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const relationSQL = `SELECT c.oid, n.nspname, c.relname, c.relkind::text, COALESCE(obj_description(c.oid, 'pg_class'), '')
 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
 WHERE n.nspname = $1::text AND c.relname = $2::text AND c.relkind::text = ANY('{r,p,f,v,m}') AND ` + relationVisible

// columnsSQL reads the columns of the relation with the oid $1.
//
// Implements: J-04@1/FR-11
//
// Follows: ADR-15@1
const columnsSQL = `SELECT a.attnum::int, a.attname::text, format_type(a.atttypid, a.atttypmod), a.attnotnull,
 COALESCE(pg_get_expr(d.adbin, d.adrelid), ''), a.attidentity::text, a.attgenerated::text,
 COALESCE(col_description(a.attrelid, a.attnum), '')
 FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
 WHERE a.attrelid = $1::oid AND a.attnum > 0 AND NOT a.attisdropped ORDER BY a.attnum`

// relationKinds maps pg_class.relkind to the reported kind.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
var relationKinds = map[string]string{
	"r": "table", "p": "partitioned table", "f": "foreign table",
	"v": "view", "m": "materialized view",
}

// list runs a keyset-paginated query. scan reads the item columns after the
// three key columns. If check is set and the first page is empty it must
// confirm that the addressed relation exists, otherwise the result is
// ErrNotFound.
//
// Implements: J-04@1/FR-04, J-04@1/FR-06, J-04@1/FR-11
//
// Satisfies: J-04@1/AC-03, J-04@1/AC-07
//
// Follows: ADR-15@1, ADR-17@1
func list[T any](ctx context.Context, c *Catalog, tool, filter string, req Request, sql string, extra []any,
	scan func(rows pgx.Rows) (T, error), check func(ctx context.Context, tx pgx.Tx) (bool, error)) (Page[T], error) {
	if req.Limit < 1 {
		return Page[T]{}, fmt.Errorf("%w: must be at least 1", ErrInvalidLimit)
	}
	cur, err := decodeCursor(req.Cursor, tool, filter)
	if err != nil {
		return Page[T]{}, err
	}
	var k key
	if cur != nil {
		k = *cur
	}
	args := append([]any{cur != nil, k[0], k[1], k[2], req.Limit + 1}, extra...)

	page := Page[T]{Items: []T{}}
	var domain error
	err = c.runner.ReadOnly(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		var last key
		for rows.Next() {
			var cur key
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			for i := range cur {
				cur[i], _ = vals[i].(string)
			}
			if len(page.Items) == req.Limit {
				page.NextCursor = encodeCursor(tool, filter, last)
				break
			}
			item, err := scan(rows)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, item)
			last = cur
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(page.Items) == 0 && req.Cursor == "" && check != nil {
			ok, err := check(ctx, tx)
			if err != nil {
				return err
			}
			if !ok {
				domain = ErrNotFound
			}
		}
		return nil
	})
	if err != nil {
		return Page[T]{}, err
	}
	if domain != nil {
		return Page[T]{}, domain
	}
	return page, nil
}

// systemFilter returns the cursor filter text of a system-schema and
// schema selection.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
func systemFilter(req Request) string {
	return fmt.Sprintf("%t|%s|%s", req.IncludeSystem, req.Schema, req.Table)
}

// relationExists returns a check function for list: the relation of req
// exists and is accessible.
//
// Implements: J-04@1/FR-06
//
// Satisfies: J-04@1/AC-04
//
// Follows: ADR-16@1
func relationExists(req Request) func(ctx context.Context, tx pgx.Tx) (bool, error) {
	return func(ctx context.Context, tx pgx.Tx) (bool, error) {
		rows, err := tx.Query(ctx, relationSQL, req.Schema, req.Table)
		if err != nil {
			return false, err
		}
		defer rows.Close()
		found := rows.Next()
		rows.Close()
		return found, rows.Err()
	}
}

// Schemas lists the accessible schemas.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04
//
// Satisfies: J-04@1/AC-02, J-04@1/AC-03
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Schemas(ctx context.Context, req Request) (Page[Schema], error) {
	req.Schema, req.Table = "", ""
	return list(ctx, c, listSchemas, systemFilter(req), req, schemasSQL, []any{req.IncludeSystem},
		func(rows pgx.Rows) (Schema, error) {
			var s Schema
			var k1, k2, k3 string
			err := rows.Scan(&k1, &k2, &k3, &s.Name, &s.Comment)
			return s, err
		}, nil)
}

// relations lists tables or views.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04, J-04@1/FR-06
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) relations(ctx context.Context, tool string, kinds []string, req Request) (Page[Relation], error) {
	req.Table = ""
	return list(ctx, c, tool, systemFilter(req), req, relationsSQL, []any{req.IncludeSystem, req.Schema, kinds},
		func(rows pgx.Rows) (Relation, error) {
			var r Relation
			var k1, k2, k3, kind string
			if err := rows.Scan(&k1, &k2, &k3, &r.Schema, &r.Name, &kind, &r.Comment); err != nil {
				return r, err
			}
			r.Kind = relationKinds[kind]
			return r, nil
		}, nil)
}

// Tables lists the accessible tables, partitioned tables and foreign
// tables.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04
//
// Satisfies: J-04@1/AC-02, J-04@1/AC-03, J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Tables(ctx context.Context, req Request) (Page[Relation], error) {
	return c.relations(ctx, listTables, []string{"r", "p", "f"}, req)
}

// Views lists the accessible views and materialized views.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04
//
// Satisfies: J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Views(ctx context.Context, req Request) (Page[Relation], error) {
	return c.relations(ctx, listViews, []string{"v", "m"}, req)
}

// Describe returns a table or view with its columns, or ErrNotFound.
//
// Implements: J-04@1/FR-01, J-04@1/FR-05, J-04@1/FR-06
//
// Satisfies: J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1
func (c *Catalog) Describe(ctx context.Context, schema, table string) (Description, error) {
	d := Description{Columns: []Column{}}
	found := false
	err := c.runner.ReadOnly(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var oid uint32
		var kind string
		err := tx.QueryRow(ctx, relationSQL, schema, table).Scan(&oid, &d.Schema, &d.Name, &kind, &d.Comment)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		d.Kind = relationKinds[kind]
		rows, err := tx.Query(ctx, columnsSQL, oid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var col Column
			var identity, generated string
			if err := rows.Scan(&col.Position, &col.Name, &col.Type, &col.NotNull, &col.Default, &identity, &generated, &col.Comment); err != nil {
				return err
			}
			switch identity {
			case "a":
				col.Identity = "always"
			case "d":
				col.Identity = "by default"
			}
			col.Generated = generated != ""
			d.Columns = append(d.Columns, col)
		}
		return rows.Err()
	})
	if err != nil {
		return Description{}, err
	}
	if !found {
		return Description{}, ErrNotFound
	}
	return d, nil
}

// Indexes lists the indexes of the table in req.
//
// Implements: J-04@1/FR-01, J-04@1/FR-04, J-04@1/FR-05, J-04@1/FR-06
//
// Satisfies: J-04@1/AC-03, J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Indexes(ctx context.Context, req Request) (Page[Index], error) {
	return list(ctx, c, listIndexes, systemFilter(req), req, indexesSQL, []any{req.Schema, req.Table},
		func(rows pgx.Rows) (Index, error) {
			var i Index
			var k1, k2, k3 string
			err := rows.Scan(&k1, &k2, &k3, &i.Name, &i.Unique, &i.Primary, &i.Method, &i.Columns, &i.Definition)
			if i.Columns == nil {
				i.Columns = []string{}
			}
			return i, err
		}, relationExists(req))
}

// constraintTypes maps pg_constraint.contype to the reported type.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
var constraintTypes = map[string]string{
	"p": "primary key", "f": "foreign key", "u": "unique", "c": "check",
	"x": "exclusion", "n": "not null", "t": "constraint trigger",
}

// Constraints lists the constraints of the table in req.
//
// Implements: J-04@1/FR-01, J-04@1/FR-04, J-04@1/FR-05, J-04@1/FR-06
//
// Satisfies: J-04@1/AC-03, J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Constraints(ctx context.Context, req Request) (Page[Constraint], error) {
	return list(ctx, c, listConstrs, systemFilter(req), req, constraintsSQL, []any{req.Schema, req.Table},
		func(rows pgx.Rows) (Constraint, error) {
			var con Constraint
			var k1, k2, k3, typ string
			err := rows.Scan(&k1, &k2, &k3, &con.Name, &typ, &con.Columns,
				&con.ReferencedSchema, &con.ReferencedTable, &con.ReferencedColumns, &con.Definition)
			con.Type = constraintTypes[typ]
			if con.Type == "" {
				con.Type = typ
			}
			if con.Columns == nil {
				con.Columns = []string{}
			}
			if len(con.ReferencedColumns) == 0 {
				con.ReferencedColumns = nil
			}
			return con, err
		}, relationExists(req))
}

// functionKinds maps pg_proc.prokind to the reported kind.
//
// Implements: J-04@1/FR-05
//
// Follows: ADR-16@1
var functionKinds = map[string]string{
	"f": "function", "p": "procedure", "a": "aggregate", "w": "window",
}

// Functions lists the executable functions, procedures and aggregates
// without their bodies.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04, J-04@1/FR-05
//
// Satisfies: J-04@1/AC-02, J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Functions(ctx context.Context, req Request) (Page[Function], error) {
	req.Table = ""
	return list(ctx, c, listFunctions, systemFilter(req), req, functionsSQL, []any{req.IncludeSystem, req.Schema},
		func(rows pgx.Rows) (Function, error) {
			var f Function
			var k1, k2, k3, kind string
			err := rows.Scan(&k1, &k2, &k3, &f.Schema, &f.Name, &kind, &f.Arguments, &f.Result, &f.Comment)
			f.Kind = functionKinds[kind]
			return f, err
		}, nil)
}

// Sequences lists the accessible sequences.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04, J-04@1/FR-05
//
// Satisfies: J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Sequences(ctx context.Context, req Request) (Page[Sequence], error) {
	req.Table = ""
	return list(ctx, c, listSequences, systemFilter(req), req, sequencesSQL, []any{req.IncludeSystem, req.Schema},
		func(rows pgx.Rows) (Sequence, error) {
			var s Sequence
			var k1, k2, k3 string
			err := rows.Scan(&k1, &k2, &k3, &s.Schema, &s.Name, &s.DataType, &s.Start, &s.Increment, &s.Min, &s.Max, &s.Cycle, &s.Comment)
			return s, err
		}, nil)
}

// Extensions lists the installed extensions in accessible schemas.
//
// Implements: J-04@1/FR-01, J-04@1/FR-02, J-04@1/FR-03, J-04@1/FR-04, J-04@1/FR-05
//
// Satisfies: J-04@1/AC-04
//
// Follows: ADR-15@1, ADR-16@1, ADR-17@1
func (c *Catalog) Extensions(ctx context.Context, req Request) (Page[Extension], error) {
	req.Schema, req.Table = "", ""
	return list(ctx, c, listExtensions, systemFilter(req), req, extensionsSQL, []any{req.IncludeSystem},
		func(rows pgx.Rows) (Extension, error) {
			var e Extension
			var k1, k2, k3 string
			err := rows.Scan(&k1, &k2, &k3, &e.Name, &e.Version, &e.Schema, &e.Comment)
			return e, err
		}, nil)
}

// Reader is the discovery view of a Catalog that tools and resources
// depend on; *Catalog implements it.
//
// Implements: J-04@1/FR-12
//
// Follows: ADR-15@1
type Reader interface {
	// Schemas lists the accessible schemas.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Schemas(ctx context.Context, req Request) (Page[Schema], error)
	// Tables lists the accessible tables.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Tables(ctx context.Context, req Request) (Page[Relation], error)
	// Views lists the accessible views.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Views(ctx context.Context, req Request) (Page[Relation], error)
	// Describe returns a table or view with its columns.
	//
	// Implements: J-04@1/FR-05
	//
	// Follows: ADR-16@1
	Describe(ctx context.Context, schema, table string) (Description, error)
	// Indexes lists the indexes of a table.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Indexes(ctx context.Context, req Request) (Page[Index], error)
	// Constraints lists the constraints of a table.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Constraints(ctx context.Context, req Request) (Page[Constraint], error)
	// Functions lists the executable functions.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Functions(ctx context.Context, req Request) (Page[Function], error)
	// Sequences lists the accessible sequences.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Sequences(ctx context.Context, req Request) (Page[Sequence], error)
	// Extensions lists the installed extensions.
	//
	// Implements: J-04@1/FR-01
	//
	// Follows: ADR-16@1
	Extensions(ctx context.Context, req Request) (Page[Extension], error)
}
