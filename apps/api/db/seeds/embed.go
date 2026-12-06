// Package seeds embeds the idempotent seed SQL files.
package seeds

import "embed"

// FS contains the seed SQL files, applied in file name order.
//
//go:embed *.sql
var FS embed.FS
