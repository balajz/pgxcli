package commands

import (
	"context"

	"github.com/balajz/pgxcli/internal/database/result"
	"github.com/balajz/pgxcli/internal/pgcatalog"
	"github.com/jackc/pgx/v5"
)

// CatalogDefinitions provides commands backed by PostgreSQL's system catalogs.
func CatalogDefinitions(db pgcatalog.Queryer) []Definition {
	return []Definition{
		{
			Name: "\\dt", Usage: "\\dt[+] [pattern]", Description: "List tables.",
			AllowPlus: true, ShowTiming: true,
			Run: func(ctx context.Context, input Invocation) (Result, error) {
				return tableResult(pgcatalog.ListTables(ctx, db, input.Arguments, input.Verbose))
			},
		},
		{
			Name: "\\dx", Usage: "\\dx [pattern], \\dx+ [extension]", Description: "List extensions and their objects.",
			AllowPlus: true, ShowTiming: true,
			Run: func(ctx context.Context, input Invocation) (Result, error) {
				if input.Verbose {
					return describeExtensions(ctx, db, input.Arguments)
				}
				return tableResult(pgcatalog.ListExtensions(ctx, db, input.Arguments))
			},
		},
	}
}

func tableResult(rows pgx.Rows, err error) (Result, error) {
	if err != nil {
		return Result{}, err
	}
	data, err := result.NewSpecialRow(rows)
	if err != nil {
		return Result{}, err
	}
	return Result{Sections: []Section{{Table: &Table{Columns: data.Columns(), Rows: data.Data()}}}}, nil
}

func describeExtensions(ctx context.Context, db pgcatalog.Queryer, name string) (Result, error) {
	details, err := pgcatalog.DescribeExtensions(ctx, db, name)
	if err != nil {
		return Result{}, err
	}
	if len(details) == 0 {
		return Result{Sections: []Section{{Text: "No matching extensions."}}}, nil
	}

	sections := make([]Section, 0, len(details))
	for _, detail := range details {
		rows := make([][]any, 0, len(detail.Objects))
		for _, object := range detail.Objects {
			rows = append(rows, []any{object})
		}
		sections = append(sections, Section{
			Title: detail.Name,
			Table: &Table{Columns: []string{"Object Description"}, Rows: rows},
		})
	}
	return Result{Sections: sections}, nil
}
