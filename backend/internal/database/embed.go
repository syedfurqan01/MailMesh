package database

import (
	"embed"
)

// MigrationsFS embeds SQL migration files from the repo migrations directory.
//
//go:embed migrations/*.sql
var MigrationsFS embed.FS
