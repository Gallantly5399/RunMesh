package store_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Gallantly5399/runmesh/internal/store"
)

// testDatabaseEnv names the database used by the PostgreSQL tests.
// The tests create and drop their own schemas and never touch existing tables.
const testDatabaseEnv = "RUNMESH_TEST_DATABASE_URL"

// testDatabase is an isolated schema plus an independent connection to inspect it.
type testDatabase struct {
	url    string // connects with the schema as search_path
	schema string // also used as application_name to count open connections
	admin  *pgx.Conn
}

func newTestDatabase(t *testing.T) *testDatabase {
	t.Helper()
	baseURL := os.Getenv(testDatabaseEnv)
	if baseURL == "" {
		if ci := os.Getenv("CI"); ci == "true" {
			t.Fatalf("%s must be set in CI", testDatabaseEnv)
		}
		t.Skipf("%s is not set", testDatabaseEnv)
	}

	ctx := testContext(t)
	admin, err := pgx.Connect(ctx, baseURL)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	var suffix [6]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatalf("generate schema name: %v", err)
	}
	schema := "runmesh_test_" + hex.EncodeToString(suffix[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanupCtx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
		if err := admin.Close(cleanupCtx); err != nil {
			t.Errorf("close admin connection: %v", err)
		}
	})

	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("%s must be a postgres:// URL", testDatabaseEnv)
	}
	query := u.Query()
	query.Set("search_path", schema)
	query.Set("application_name", schema)
	u.RawQuery = query.Encode()

	return &testDatabase{url: u.String(), schema: schema, admin: admin}
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func (d *testDatabase) exec(t *testing.T, sql string) {
	t.Helper()
	if _, err := d.admin.Exec(testContext(t), sql); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func (d *testDatabase) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := d.admin.QueryRow(testContext(t), sql, args...).Scan(&n); err != nil {
		t.Fatalf("query %q: %v", sql, err)
	}
	return n
}

// requireNoConnections waits briefly because the server drops closed sessions asynchronously.
func (d *testDatabase) requireNoConnections(t *testing.T) {
	t.Helper()
	const query = "SELECT count(*) FROM pg_stat_activity WHERE application_name = $1"
	deadline := time.Now().Add(3 * time.Second)
	for {
		open := d.count(t, query, d.schema)
		if open == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d database connections are still open, want 0", open)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestOpenPostgresCreatesSchema(t *testing.T) {
	db := newTestDatabase(t)

	st, err := store.OpenPostgres(testContext(t), db.url)
	if err != nil {
		t.Fatalf("OpenPostgres() error = %v", err)
	}
	defer st.Close()

	tables := db.count(t,
		"SELECT count(*) FROM pg_tables WHERE schemaname = $1 AND tablename = 'runs'", db.schema)
	if tables != 1 {
		t.Fatalf("runs tables after OpenPostgres() = %d, want 1", tables)
	}
}

func TestOpenPostgresKeepsExistingData(t *testing.T) {
	db := newTestDatabase(t)

	first, err := store.OpenPostgres(testContext(t), db.url)
	if err != nil {
		t.Fatalf("first OpenPostgres() error = %v", err)
	}
	first.Close()

	db.exec(t, `INSERT INTO `+db.schema+`.runs (
			id, request_key, spec, experiment, title, platform,
			resource, state, result_state, created_at, updated_at
		) VALUES (
			'id-1', 'req-1', '{}', 'EXP-1', 'First run', 'auto',
			'cpu', 'queued', 'pending', now(), now()
		)`)

	second, err := store.OpenPostgres(testContext(t), db.url)
	if err != nil {
		t.Fatalf("second OpenPostgres() error = %v", err)
	}
	defer second.Close()

	if rows := db.count(t, "SELECT count(*) FROM "+db.schema+".runs"); rows != 1 {
		t.Fatalf("rows after reopening = %d, want 1", rows)
	}
}

func TestPostgresStoreCloseReleasesConnections(t *testing.T) {
	db := newTestDatabase(t)

	st, err := store.OpenPostgres(testContext(t), db.url)
	if err != nil {
		t.Fatalf("OpenPostgres() error = %v", err)
	}
	st.Close()
	db.requireNoConnections(t)
}

func TestOpenPostgresReleasesConnectionsWhenMigrationFails(t *testing.T) {
	db := newTestDatabase(t)
	// An unrelated table with the same name makes the first migration fail.
	db.exec(t, "CREATE TABLE "+db.schema+".runs (n INT)")

	st, err := store.OpenPostgres(testContext(t), db.url)
	if err == nil {
		st.Close()
		t.Fatal("OpenPostgres() error = nil, want a migration error")
	}
	if st != nil {
		t.Errorf("OpenPostgres() store = %v, want nil on error", st)
	}
	db.requireNoConnections(t)
}

// These cases need no database, so they also run when testDatabaseEnv is unset.
func TestOpenPostgresRejectsUnusableURL(t *testing.T) {
	const password = "s3cret-value"
	tests := []struct {
		name string
		url  string
	}{
		{name: "unreachable server", url: "postgres://runmesh:" + password + "@127.0.0.1:1/runmesh?sslmode=disable"},
		{name: "malformed port", url: "postgres://runmesh:" + password + "@127.0.0.1:port/runmesh"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, err := store.OpenPostgres(testContext(t), tt.url)
			if err == nil {
				st.Close()
				t.Fatal("OpenPostgres() error = nil, want an error")
			}
			if st != nil {
				t.Errorf("OpenPostgres() store = %v, want nil on error", st)
			}
			if strings.Contains(err.Error(), password) {
				t.Error("OpenPostgres() error message contains the database password")
			}
		})
	}
}
