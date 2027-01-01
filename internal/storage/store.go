// Package storage persists the pharmacy domain in SQLite.
package storage

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ErrNotFound is returned when a record the caller named does not exist.
var ErrNotFound = errors.New("not found")

// ErrLotBranchMismatch is returned when a transfer line's lot is not in the
// branch the transfer starts from.
var ErrLotBranchMismatch = errors.New("lot does not belong to transfer source branch")

// Store is a SQLite-backed repository for the pharmacy domain.
type Store struct {
	db *gorm.DB
}

// Open opens the SQLite database at path, enables foreign keys, keeps a single
// connection so an in-memory database is shared, and applies pending migrations.
//
// A file written by the earlier flat schema cannot be migrated: it is archived
// next to the original and a fresh database is created, because the redesign
// replaces the old tables instead of migrating their rows.
func Open(path string) (*Store, error) {
	db, sqlDB, err := openConnection(path)
	if err != nil {
		return nil, err
	}
	legacy, err := isLegacyDatabase(db)
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	if legacy {
		sqlDB.Close()
		backup, err := archiveLegacyFile(path)
		if err != nil {
			return nil, err
		}
		log.Printf("storage: archived pre-redesign database to %s; starting a fresh one", backup)
		db, sqlDB, err = openConnection(path)
		if err != nil {
			return nil, err
		}
	}
	if err := migrate(db); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func openConnection(path string) (*gorm.DB, *sql.DB, error) {
	db, err := gorm.Open(sqlite.Open(withForeignKeys(path)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		sqlDB.Close()
		return nil, nil, err
	}
	return db, sqlDB, nil
}

// isLegacyDatabase reports whether the file holds tables from before the
// versioned migrations: no applied migration and an old products table.
func isLegacyDatabase(db *gorm.DB) (bool, error) {
	if db.Migrator().HasTable("schema_migrations") {
		var applied int64
		if err := db.Table("schema_migrations").Count(&applied).Error; err != nil {
			return false, err
		}
		if applied > 0 {
			return false, nil
		}
	}
	return db.Migrator().HasTable("products"), nil
}

// archiveLegacyFile renames the database and its sidecar files so the old file
// stays as a backup next to the fresh one.
func archiveLegacyFile(path string) (string, error) {
	if path == "" || strings.HasPrefix(path, ":memory:") || strings.HasPrefix(path, "file::memory:") {
		return "", errors.New("cannot archive an in-memory database")
	}
	backup := path + ".pre-redesign-" + time.Now().UTC().Format("20060102T150405")
	if err := os.Rename(path, backup); err != nil {
		return "", err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(path + suffix); err == nil {
			_ = os.Rename(path+suffix, backup+suffix)
		}
	}
	return backup, nil
}

// withForeignKeys adds the driver pragma that makes SQLite enforce them.
func withForeignKeys(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_pragma=foreign_keys(1)"
}

// Close releases the database connection.
func (s *Store) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
