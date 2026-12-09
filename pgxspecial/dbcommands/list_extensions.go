package dbcommands

import (
	"context"

	"github.com/balajz/pgxcli/internal/pgcatalog"
	"github.com/balajz/pgxcli/pgxspecial"
	"github.com/balajz/pgxcli/pgxspecial/database"
)

func init() {
	pgxspecial.RegisterCommand(pgxspecial.SpecialCommandRegistry{
		Cmd:           "\\dx",
		Description:   "List extensions.",
		Syntax:        "\\dx[+] [pattern]",
		Handler:       ListExtensions,
		CaseSensitive: true,
	})
}

func ListExtensions(ctx context.Context, db database.Queryer, pattern string, verbose bool) (pgxspecial.SpecialCommandResult, error) {
	if !verbose {
		rows, err := pgcatalog.ListExtensions(ctx, db, pattern)
		return pgxspecial.RowResult{Rows: rows}, err
	}

	details, err := pgcatalog.DescribeExtensions(ctx, db, pattern)
	if err != nil {
		return nil, err
	}
	result := pgxspecial.ExtensionVerboseListResult{}
	for _, detail := range details {
		result.Results = append(result.Results, pgxspecial.ExtensionVerboseResult{
			Name: detail.Name, Description: detail.Objects,
		})
	}
	return result, nil
}
