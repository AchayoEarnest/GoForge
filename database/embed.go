// Package database embeds SQL migrations and seed content into the binaries.
package database

import "embed"

//go:embed migrations/*.sql seeds/*.json
var FS embed.FS
