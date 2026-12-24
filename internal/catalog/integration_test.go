//go:build integration

package catalog_test

import (
	"context"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"tideland.dev/go/pgmcp/internal/catalog"
	"tideland.dev/go/pgmcp/internal/config"
	"tideland.dev/go/pgmcp/internal/postgres"
)

// limitedRole is the restricted role of the visibility tests.
//
// Verifies: J-04@1/AC-02
const limitedRole = "pgmcp_it_limited"

// fixtureSQL creates the fixture schemas and objects.
//
// Verifies: J-04@1/NFR-03
var fixtureSQL = []string{
	`DROP SCHEMA IF EXISTS pgmcp_it CASCADE`,
	`DROP SCHEMA IF EXISTS pgmcp_it_hidden CASCADE`,
	`DO $$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '` + limitedRole + `') THEN CREATE ROLE ` + limitedRole + ` LOGIN PASSWORD 'pw-test-only'; END IF; END $$`,
	`DROP OWNED BY ` + limitedRole,
	`CREATE SCHEMA pgmcp_it`,
	`CREATE SCHEMA pgmcp_it_hidden`,
	`CREATE TABLE pgmcp_it.customers (id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name text NOT NULL DEFAULT 'x', email text UNIQUE, name_len integer GENERATED ALWAYS AS (length(name)) STORED)`,
	`COMMENT ON TABLE pgmcp_it.customers IS 'the customers'`,
	`COMMENT ON COLUMN pgmcp_it.customers.email IS 'contact'`,
	`CREATE TABLE pgmcp_it.orders (id serial PRIMARY KEY, customer_id integer NOT NULL REFERENCES pgmcp_it.customers(id), total numeric(10,2) CHECK (total >= 0))`,
	`CREATE INDEX orders_customer_idx ON pgmcp_it.orders (customer_id, total)`,
	`CREATE TABLE pgmcp_it.secret (v text)`,
	`CREATE VIEW pgmcp_it.big_orders AS SELECT * FROM pgmcp_it.orders WHERE total > 100`,
	`CREATE FUNCTION pgmcp_it.add(a integer, b integer) RETURNS integer LANGUAGE sql AS 'SELECT a + b'`,
	`CREATE FUNCTION pgmcp_it.private_fn() RETURNS integer LANGUAGE sql AS 'SELECT 1'`,
	`REVOKE EXECUTE ON FUNCTION pgmcp_it.private_fn() FROM PUBLIC`,
	`CREATE SEQUENCE pgmcp_it.ticket_seq`,
	`CREATE TABLE pgmcp_it_hidden.t (v text)`,
	`GRANT USAGE ON SCHEMA pgmcp_it TO ` + limitedRole,
	`GRANT SELECT ON pgmcp_it.customers, pgmcp_it.orders, pgmcp_it.big_orders TO ` + limitedRole,
	`GRANT USAGE ON SEQUENCE pgmcp_it.ticket_seq TO ` + limitedRole,
}

// open sets up the fixture and returns catalogs for the superuser and the
// restricted role. It skips the test without PGMCP_TEST_DSN.
//
// Verifies: J-04@1/NFR-03
func open(t *testing.T) (admin, limited *catalog.Catalog) {
	t.Helper()
	dsn := os.Getenv("PGMCP_TEST_DSN")
	if dsn == "" {
		t.Skip("PGMCP_TEST_DSN not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	setup, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range fixtureSQL {
		if _, err := setup.Exec(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	t.Cleanup(func() {
		c := context.Background()
		for _, q := range []string{`DROP SCHEMA pgmcp_it CASCADE`, `DROP SCHEMA pgmcp_it_hidden CASCADE`, `DROP OWNED BY ` + limitedRole, `DROP ROLE ` + limitedRole} {
			setup.Exec(c, q)
		}
		setup.Close(c)
	})

	pool := func(dsn string) *catalog.Catalog {
		cfg, err := config.Parse("[database]\nsslmode = \"prefer\"\n", "it", func(k string) string {
			if k == "DATABASE_URL" {
				return dsn
			}
			return ""
		})
		if err != nil {
			t.Fatal(err)
		}
		p, err := postgres.Open(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return catalog.New(p)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(limitedRole, "pw-test-only")
	return pool(dsn), pool(u.String())
}

// names collects the names of relations.
//
// Verifies: J-04@1/NFR-03
func names(p catalog.Page[catalog.Relation]) []string {
	out := []string{}
	for _, r := range p.Items {
		out = append(out, r.Schema+"."+r.Name)
	}
	return out
}

// TestIntegrationVisibility verifies that each role sees only accessible
// objects and that system schemas are hidden by default.
//
// Verifies: J-04@1/FR-02, J-04@1/FR-03, J-04@1/AC-02
func TestIntegrationVisibility(t *testing.T) {
	admin, limited := open(t)
	ctx := context.Background()
	req := catalog.Request{Schema: "pgmcp_it", Limit: 50}

	a, err := admin.Tables(ctx, req)
	if err != nil || len(a.Items) != 3 {
		t.Fatalf("admin tables = %v, %v", names(a), err)
	}
	l, err := limited.Tables(ctx, req)
	if err != nil || len(l.Items) != 2 {
		t.Fatalf("limited tables = %v, %v", names(l), err)
	}
	if v, _ := limited.Views(ctx, req); len(v.Items) != 1 || v.Items[0].Kind != "view" {
		t.Errorf("views = %+v", v)
	}

	for _, c := range []struct {
		who string
		cat *catalog.Catalog
		n   int
	}{{"admin", admin, 1}, {"limited", limited, 0}} {
		fn, err := c.cat.Functions(ctx, catalog.Request{Schema: "pgmcp_it", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for _, f := range fn.Items {
			if f.Name == "private_fn" {
				got++
			}
		}
		if got != c.n {
			t.Errorf("%s sees private_fn %d times", c.who, got)
		}
	}

	schemas, _ := limited.Schemas(ctx, catalog.Request{Limit: 200})
	for _, s := range schemas.Items {
		if s.Name == "pgmcp_it_hidden" || s.Name == "pg_catalog" || s.Name == "information_schema" {
			t.Errorf("limited sees schema %s", s.Name)
		}
	}
	sys, _ := admin.Schemas(ctx, catalog.Request{Limit: 200, IncludeSystem: true})
	found := false
	for _, s := range sys.Items {
		found = found || s.Name == "pg_catalog"
	}
	if !found {
		t.Error("include_system did not return pg_catalog")
	}
	if _, err := limited.Describe(ctx, "pgmcp_it", "secret"); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("describe inaccessible = %v", err)
	}
	if sq, err := limited.Sequences(ctx, catalog.Request{Schema: "pgmcp_it", Limit: 50}); err != nil || len(sq.Items) != 1 || sq.Items[0].Name != "ticket_seq" && sq.Items[0].Name != "orders_id_seq" {
		t.Errorf("sequences = %+v, %v", sq, err)
	}
}

// TestIntegrationDescribe verifies columns, indexes, constraints and
// functions.
//
// Verifies: J-04@1/FR-05, J-04@1/FR-06, J-04@1/AC-04
func TestIntegrationDescribe(t *testing.T) {
	admin, _ := open(t)
	ctx := context.Background()
	d, err := admin.Describe(ctx, "pgmcp_it", "customers")
	if err != nil || d.Comment != "the customers" || len(d.Columns) != 4 {
		t.Fatalf("describe = %+v, %v", d, err)
	}
	id, name, email, gen := d.Columns[0], d.Columns[1], d.Columns[2], d.Columns[3]
	if id.Identity != "always" || !id.NotNull || name.Default != "'x'::text" || email.Comment != "contact" || !gen.Generated || id.Position != 1 {
		t.Errorf("columns = %+v", d.Columns)
	}
	if _, err := admin.Describe(ctx, "pgmcp_it", "nope"); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("missing = %v", err)
	}

	idx, err := admin.Indexes(ctx, catalog.Request{Schema: "pgmcp_it", Table: "orders", Limit: 10})
	if err != nil || len(idx.Items) != 2 {
		t.Fatalf("indexes = %+v, %v", idx, err)
	}
	var custIdx catalog.Index
	for _, i := range idx.Items {
		if i.Name == "orders_customer_idx" {
			custIdx = i
		}
	}
	if custIdx.Method != "btree" || len(custIdx.Columns) != 2 || custIdx.Columns[0] != "customer_id" || custIdx.Unique {
		t.Errorf("index = %+v", custIdx)
	}

	cons, err := admin.Constraints(ctx, catalog.Request{Schema: "pgmcp_it", Table: "orders", Limit: 10})
	if err != nil || len(cons.Items) != 3 {
		t.Fatalf("constraints = %+v, %v", cons, err)
	}
	types := map[string]catalog.Constraint{}
	for _, c := range cons.Items {
		types[c.Type] = c
	}
	fk := types["foreign key"]
	if fk.ReferencedTable != "customers" || fk.ReferencedSchema != "pgmcp_it" || len(fk.ReferencedColumns) != 1 || fk.Columns[0] != "customer_id" {
		t.Errorf("fk = %+v", fk)
	}
	if types["primary key"].Name == "" || types["check"].Definition == "" {
		t.Errorf("constraints = %+v", cons.Items)
	}
	if _, err := admin.Indexes(ctx, catalog.Request{Schema: "pgmcp_it", Table: "nope", Limit: 10}); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("indexes of missing table = %v", err)
	}

	fn, err := admin.Functions(ctx, catalog.Request{Schema: "pgmcp_it", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fn.Items {
		if f.Name == "add" && (f.Arguments != "a integer, b integer" || f.Result != "integer" || f.Kind != "function") {
			t.Errorf("add = %+v", f)
		}
	}
	ext, err := admin.Extensions(ctx, catalog.Request{Limit: 10, IncludeSystem: true})
	if err != nil || len(ext.Items) == 0 || ext.Items[0].Name != "plpgsql" {
		t.Errorf("extensions = %+v, %v", ext, err)
	}
}

// TestIntegrationPagination verifies keyset paging with a small limit and
// the rejection of cursors of another request.
//
// Verifies: J-04@1/FR-04, J-04@1/NFR-05, J-04@1/AC-03
func TestIntegrationPagination(t *testing.T) {
	admin, _ := open(t)
	ctx := context.Background()
	req := catalog.Request{Schema: "pgmcp_it", Limit: 2}
	var all []string
	pages := 0
	for {
		p, err := admin.Tables(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		pages++
		all = append(all, names(p)...)
		if p.NextCursor == "" {
			break
		}
		if len(p.Items) != 2 {
			t.Fatalf("page %d has %d items", pages, len(p.Items))
		}
		req.Cursor = p.NextCursor
	}
	want := []string{"pgmcp_it.customers", "pgmcp_it.orders", "pgmcp_it.secret"}
	if pages != 2 || len(all) != 3 || all[0] != want[0] || all[1] != want[1] || all[2] != want[2] {
		t.Errorf("pages = %d, items = %v", pages, all)
	}

	first, _ := admin.Tables(ctx, catalog.Request{Schema: "pgmcp_it", Limit: 1})
	for name, bad := range map[string]func() error{
		"other tool": func() error {
			_, err := admin.Views(ctx, catalog.Request{Schema: "pgmcp_it", Limit: 1, Cursor: first.NextCursor})
			return err
		},
		"other schema": func() error {
			_, err := admin.Tables(ctx, catalog.Request{Schema: "public", Limit: 1, Cursor: first.NextCursor})
			return err
		},
		"malformed": func() error { _, err := admin.Tables(ctx, catalog.Request{Limit: 1, Cursor: "%%"}); return err },
	} {
		if err := bad(); !errors.Is(err, catalog.ErrInvalidCursor) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
