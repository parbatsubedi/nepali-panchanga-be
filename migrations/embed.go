// Package migrations holds the forward-only SQL migrations.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
