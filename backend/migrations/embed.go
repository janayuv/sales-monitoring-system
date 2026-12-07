package migrations

import "embed"

// Files embeds all versioned SQL migration scripts in execution order.
//
//go:embed *.sql
var Files embed.FS
