// Package storage persists the pharmacy domain in SQLite.
package storage

import (
	"errors"
	"strings"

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
func Open(path string) (*Store, error) {
	db, err := gorm.Open(sqlite.Open(withForeignKeys(path)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		sqlDB.Close()
		return nil, err
	}
	if err := migrate(db); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return &Store{db: db}, nil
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
