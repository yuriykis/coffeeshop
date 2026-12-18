// Package db holds the barista service's database migrations.
package db

import "embed"

// Migrations contains the SQL migration files, compiled into the binary so
// the service can migrate its schema without files on disk.
//
//go:embed migrations/*.sql
var Migrations embed.FS
