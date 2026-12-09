package dbcommands

import "github.com/balajz/pgxcli/internal/pgcatalog"

func sqlNamePattern(pattern string) (schema, table string) {
	return pgcatalog.NamePattern(pattern)
}
