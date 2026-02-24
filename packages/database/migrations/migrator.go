package database

import (
	"embed"
	"errors"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
)

//go:embed sql/*.sql
var sqlFiles embed.FS

type Migrator struct {
	Log logcontract.Logger
	DSN string // postgres://user:pass@host:port/dbname?sslmode=disable
}

func (m Migrator) newMigrate() (*migrate.Migrate, error) {
	src, err := iofs.New(sqlFiles, "sql")
	if err != nil {
		return nil, err
	}
	return migrate.NewWithSourceInstance("iofs", src, m.DSN)
}

func (m Migrator) Migrate() {
	m.Log.Info("Running migrations")

	mg, err := m.newMigrate()
	if err != nil {
		m.Log.Error("Error initializing migrator", err)
		return
	}
	defer mg.Close()

	if err := mg.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		m.Log.Error("Error running migrations", err)
		return
	}
	m.Log.Info("Migrations applied")
}

func (m Migrator) Rollback() {
	m.Log.Info("Rolling back migrations")

	mg, err := m.newMigrate()
	if err != nil {
		m.Log.Error("Error initializing migrator", err)
		return
	}
	defer mg.Close()

	if err := mg.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		m.Log.Error("Error rolling back migrations", err)
		return
	}
	m.Log.Info("Migrations rolled back")
}

func (m Migrator) Version() {
	mg, err := m.newMigrate()
	if err != nil {
		m.Log.Error("Error initializing migrator", err)
		return
	}
	defer mg.Close()

	version, dirty, err := mg.Version()
	if err != nil {
		m.Log.Error("Error reading migration version", err)
		return
	}
	m.Log.Info("Migration version", "version", version, "dirty", dirty)
}
