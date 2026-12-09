package pgcatalog

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// ListExtensions returns extension metadata matching the optional name pattern.
func ListExtensions(ctx context.Context, db Queryer, pattern string) (pgx.Rows, error) {
	query := `
	 SELECT e.extname AS name,
             e.extversion AS version,
             n.nspname AS schema,
             c.description AS description
      FROM pg_catalog.pg_extension e
           LEFT JOIN pg_catalog.pg_namespace n
             ON n.oid = e.extnamespace
           LEFT JOIN pg_catalog.pg_description c
             ON c.objoid = e.oid
                AND c.classoid = 'pg_catalog.pg_extension'::pg_catalog.regclass
	`

	var args []any
	if pattern != "" {
		_, tablePattern := NamePattern(pattern)
		query += " WHERE e.extname ~ $1"
		args = append(args, tablePattern)
	}

	return db.Query(ctx, query+" ORDER BY 1, 2", args...)
}

// Extension lists the PostgreSQL objects supplied by an installed extension.
type Extension struct {
	Name    string
	Objects []string
}

// DescribeExtensions reads extensions and their member objects in one query.
// The verbose form accepts an exact extension name, or all extensions when empty.
func DescribeExtensions(ctx context.Context, db Queryer, name string) ([]Extension, error) {
	query := `
		SELECT e.extname,
		       CASE WHEN d.objid IS NOT NULL
		            THEN pg_catalog.pg_describe_object(d.classid, d.objid, 0)
		       END AS object_description
		FROM pg_catalog.pg_extension e
		LEFT JOIN pg_catalog.pg_depend d
		  ON d.refobjid = e.oid
		 AND d.refclassid = 'pg_catalog.pg_extension'::pg_catalog.regclass
		 AND d.deptype = 'e'
	`
	var args []any
	if name != "" {
		query += " WHERE e.extname = $1"
		args = append(args, name)
	}
	rows, err := db.Query(ctx, query+" ORDER BY 1, 2", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var extensions []Extension
	for rows.Next() {
		var extensionName string
		var description *string
		if err := rows.Scan(&extensionName, &description); err != nil {
			return nil, err
		}
		if len(extensions) == 0 || extensions[len(extensions)-1].Name != extensionName {
			extensions = append(extensions, Extension{Name: extensionName})
		}
		current := &extensions[len(extensions)-1]
		if description != nil {
			current.Objects = append(current.Objects, *description)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return extensions, nil
}
