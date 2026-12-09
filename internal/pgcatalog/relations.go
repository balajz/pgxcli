// Package pgcatalog queries PostgreSQL's system catalogs.
package pgcatalog

import (
	"context"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Queryer runs a query on the current PostgreSQL session.
type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// ListTables returns visible ordinary and partitioned tables matching the optional pattern.
func ListTables(ctx context.Context, db Queryer, pattern string, verbose bool) (pgx.Rows, error) {
	return ListObjects(ctx, db, pattern, verbose, []string{"r", "p", ""})
}

// ListObjects lists relations of the requested PostgreSQL kinds.
func ListObjects(ctx context.Context, db Queryer, pattern string, verbose bool, relkinds []string) (pgx.Rows, error) {
	var sb strings.Builder
	args := []any{}
	argIndex := 1

	schemaRe, tableRe := NamePattern(pattern)

	sb.WriteString(
		`SELECT n.nspname as schema,
                    c.relname as name,
                    CASE c.relkind
                      WHEN 'r' THEN 'table' WHEN 'v' THEN 'view'
                      WHEN 'p' THEN 'partitioned table'
                      WHEN 'm' THEN 'materialized view' WHEN 'i' THEN 'index'
                      WHEN 'S' THEN 'sequence' WHEN 's' THEN 'special'
                      WHEN 'f' THEN 'foreign table' END
                    as type,
                    pg_catalog.pg_get_userbyid(c.relowner) as owner
	`)

	if verbose {
		sb.WriteString(`
		 ,pg_catalog.pg_size_pretty(pg_catalog.pg_table_size(c.oid)) as size,
            pg_catalog.obj_description(c.oid, 'pg_class') as description
	`)
	}

	sb.WriteString(`
	FROM pg_catalog.pg_class c
	LEFT JOIN pg_catalog.pg_namespace n
	ON n.oid = c.relnamespace
	WHERE c.relkind = ANY($` + strconv.Itoa(argIndex) + `)
	`)
	args = append(args, relkinds)
	argIndex++

	if schemaRe != "" {
		sb.WriteString("  AND n.nspname ~ $" + strconv.Itoa(argIndex) + "\n")
		args = append(args, schemaRe)
		argIndex++
	} else {
		sb.WriteString(`
		AND n.nspname <> 'pg_catalog'
		AND n.nspname <> 'information_schema'
		AND n.nspname !~ '^pg_toast'
		AND pg_catalog.pg_table_is_visible(c.oid)
		`)
	}

	if tableRe != "" {
		sb.WriteString("  AND c.relname ~ $" + strconv.Itoa(argIndex) + "\n")
		args = append(args, tableRe)
	}

	sb.WriteString("ORDER BY 1, 2;")

	return db.Query(ctx, sb.String(), args...)
}
