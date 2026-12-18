package app

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/yuriykis/coffeeshop/internal/counter/db"
)

// migrationsTable must match x-migrations-table in the Makefile, so the
// service and the migrate CLI see the same schema version.
const migrationsTable = "counter_schema_migrations"

// migrate applies all pending up migrations before the service starts.
func (a *App) migrate(pool *pgxpool.Pool) error {
	src, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}

	// Closing this *sql.DB does not close the pool.
	driver, err := migratepgx.WithInstance(
		stdlib.OpenDBFromPool(pool),
		&migratepgx.Config{MigrationsTable: migrationsTable},
	)
	if err != nil {
		return fmt.Errorf("create migrate driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}

	defer func() {
		srcErr, dbErr := m.Close()
		if closeErr := errors.Join(srcErr, dbErr); closeErr != nil {
			a.l.Error("close migrator: %s", closeErr)
		}
	}()

	err = m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		a.l.Info("migrations: schema up to date")

		return nil
	}

	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	version, _, err := m.Version()
	if err != nil {
		return fmt.Errorf("read migration version: %w", err)
	}

	a.l.Info("migrations: schema migrated to version %d", version)

	return nil
}
