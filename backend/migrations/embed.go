package migrations

import "embed"

// FS contiene los archivos SQL de migración embebidos en el binario al compilar.
//
//go:embed *.sql
var FS embed.FS
