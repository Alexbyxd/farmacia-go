package storage

import (
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openMigrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "migrations.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db handle: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	return db
}

func countTable(t *testing.T, db *gorm.DB, table string) int {
	t.Helper()
	var n int
	if err := db.Raw("SELECT COUNT(*) FROM " + table).Row().Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestMigrateAppliesInVersionOrder(t *testing.T) {
	db := openMigrationDB(t)
	fsys := fstest.MapFS{
		"0002_second.sql": {Data: []byte("CREATE TABLE second_table (id INTEGER PRIMARY KEY); INSERT INTO second_table VALUES (2);")},
		"0001_first.sql":  {Data: []byte("CREATE TABLE first_table (id INTEGER PRIMARY KEY); INSERT INTO first_table VALUES (1);")},
	}
	if err := migrateFS(db, fsys); err != nil {
		t.Fatalf("migrateFS() error = %v", err)
	}

	var names []string
	if err := db.Raw("SELECT name FROM schema_migrations ORDER BY version").Scan(&names).Error; err != nil {
		t.Fatalf("reading schema_migrations: %v", err)
	}
	if len(names) != 2 || names[0] != "0001_first.sql" || names[1] != "0002_second.sql" {
		t.Fatalf("schema_migrations names = %v, want [0001_first.sql 0002_second.sql]", names)
	}
	var missingTimes int
	if err := db.Raw("SELECT COUNT(*) FROM schema_migrations WHERE applied_at = ''").Row().Scan(&missingTimes); err != nil {
		t.Fatalf("checking applied_at: %v", err)
	}
	if missingTimes != 0 {
		t.Errorf("applied_at empty on %d rows, want 0", missingTimes)
	}
	if n := countTable(t, db, "first_table"); n != 1 {
		t.Errorf("first_table rows = %d, want 1", n)
	}
	if n := countTable(t, db, "second_table"); n != 1 {
		t.Errorf("second_table rows = %d, want 1", n)
	}
}

func TestMigrateReRunIsNoOp(t *testing.T) {
	db := openMigrationDB(t)
	fsys := fstest.MapFS{
		"0001_once.sql": {Data: []byte("CREATE TABLE runs (id INTEGER PRIMARY KEY); INSERT INTO runs VALUES (1);")},
	}
	if err := migrateFS(db, fsys); err != nil {
		t.Fatalf("first migrateFS() error = %v", err)
	}
	if err := migrateFS(db, fsys); err != nil {
		t.Fatalf("second migrateFS() error = %v, want no-op", err)
	}
	if n := countTable(t, db, "schema_migrations"); n != 1 {
		t.Errorf("schema_migrations rows = %d, want 1", n)
	}
	if n := countTable(t, db, "runs"); n != 1 {
		t.Errorf("runs rows after re-run = %d, want 1 (migration was re-applied)", n)
	}
}

func TestMigrateFailureRollsBackAndIsNotRecorded(t *testing.T) {
	db := openMigrationDB(t)
	fsys := fstest.MapFS{
		"0001_good.sql": {Data: []byte("CREATE TABLE kept (id INTEGER PRIMARY KEY); INSERT INTO kept VALUES (1);")},
		"0002_bad.sql":  {Data: []byte("CREATE TABLE rolled_back (id INTEGER PRIMARY KEY); INSERT INTO missing_table (id) VALUES (1);")},
	}
	if err := migrateFS(db, fsys); err == nil {
		t.Fatal("migrateFS() error = nil, want failure from 0002_bad.sql")
	}
	if n := countTable(t, db, "kept"); n != 1 {
		t.Errorf("kept rows = %d, want 1; earlier migration should stay applied", n)
	}
	var rolledBackTables int
	if err := db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'rolled_back'").Row().Scan(&rolledBackTables); err != nil {
		t.Fatalf("checking rolled_back table: %v", err)
	}
	if rolledBackTables != 0 {
		t.Error("rolled_back table still exists after failed migration, want rollback")
	}
	var versions []int
	if err := db.Raw("SELECT version FROM schema_migrations ORDER BY version").Scan(&versions).Error; err != nil {
		t.Fatalf("reading schema_migrations: %v", err)
	}
	if len(versions) != 1 || versions[0] != 1 {
		t.Errorf("recorded versions = %v, want [1]; failed migration must not be recorded", versions)
	}

	// Re-running still fails on the pending bad migration and still does not record it.
	if err := migrateFS(db, fsys); err == nil {
		t.Fatal("second migrateFS() error = nil, want pending bad migration to fail again")
	}
	if n := countTable(t, db, "schema_migrations"); n != 1 {
		t.Errorf("schema_migrations rows after retry = %d, want 1", n)
	}
}
