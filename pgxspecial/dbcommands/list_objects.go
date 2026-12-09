package dbcommands

import (
	"context"

	"github.com/balajz/pgxcli/internal/pgcatalog"
	"github.com/balajz/pgxcli/pgxspecial"
	"github.com/balajz/pgxcli/pgxspecial/database"
)

func init() {
	// \dt
	pgxspecial.RegisterCommand(pgxspecial.SpecialCommandRegistry{
		Cmd:         "\\dt",
		Description: "List tables.",
		Syntax:      "\\dt[+] [pattern]",
		Handler: func(ctx context.Context, db database.Queryer, pattern string, verbose bool) (pgxspecial.SpecialCommandResult, error) {
			rows, err := pgcatalog.ListTables(ctx, db, pattern, verbose)
			return pgxspecial.RowResult{Rows: rows}, err
		},
		CaseSensitive: true,
	})

	// \dv
	pgxspecial.RegisterCommand(pgxspecial.SpecialCommandRegistry{
		Cmd:         "\\dv",
		Description: "List views.",
		Syntax:      "\\dv[+] [pattern]",
		Handler: func(ctx context.Context, db database.Queryer, pattern string, verbose bool) (pgxspecial.SpecialCommandResult, error) {
			return ListObjects(ctx, db, pattern, verbose, []string{"v", "s", ""})
		},
		CaseSensitive: true,
	})

	// \dm
	pgxspecial.RegisterCommand(pgxspecial.SpecialCommandRegistry{
		Cmd:         "\\dm",
		Description: "List materialized views.",
		Syntax:      "\\dm[+] [pattern]",
		Handler: func(ctx context.Context, db database.Queryer, pattern string, verbose bool) (pgxspecial.SpecialCommandResult, error) {
			return ListObjects(ctx, db, pattern, verbose, []string{"m", "s", ""})
		},
		CaseSensitive: true,
	})

	// \ds
	pgxspecial.RegisterCommand(pgxspecial.SpecialCommandRegistry{
		Cmd:         "\\ds",
		Description: "List sequences.",
		Syntax:      "\\ds[+] [pattern]",
		Handler: func(ctx context.Context, db database.Queryer, pattern string, verbose bool) (pgxspecial.SpecialCommandResult, error) {
			return ListObjects(ctx, db, pattern, verbose, []string{"S", "s", ""})
		},
		CaseSensitive: true,
	})

	// \di
	pgxspecial.RegisterCommand(pgxspecial.SpecialCommandRegistry{
		Cmd:         "\\di",
		Description: "List indexes.",
		Syntax:      "\\di[+] [pattern]",
		Handler: func(ctx context.Context, db database.Queryer, pattern string, verbose bool) (pgxspecial.SpecialCommandResult, error) {
			return ListObjects(ctx, db, pattern, verbose, []string{"i", "s", ""})
		},
		CaseSensitive: true,
	})
}

func ListObjects(ctx context.Context, db database.Queryer, pattern string, verbose bool, relkinds []string) (pgxspecial.SpecialCommandResult, error) {
	rows, err := pgcatalog.ListObjects(ctx, db, pattern, verbose, relkinds)
	return pgxspecial.RowResult{Rows: rows}, err
}
