package pgxspecial_test

import (
	"context"
	"testing"

	"github.com/balajz/pgxcli/pgxspecial"
	"github.com/balajz/pgxcli/pgxspecial/database"
	"github.com/stretchr/testify/require"
)

func TestExecuteSpecialCommandWithoutDatabase(t *testing.T) {
	pgxspecial.RegisterCommand(pgxspecial.SpecialCommandRegistry{
		Cmd:           "\\testcmd",
		Alias:         []string{"\\testalias"},
		CaseSensitive: true,
		Handler: func(_ context.Context, _ database.Queryer, args string, verbose bool) (pgxspecial.SpecialCommandResult, error) {
			require.Equal(t, "arg1 arg2", args)
			require.True(t, verbose)
			return "test output", nil
		},
	})

	for _, input := range []string{"\\testcmd+ arg1 arg2", "\\testalias+ arg1 arg2"} {
		result, matched, err := pgxspecial.ExecuteSpecialCommand(t.Context(), nil, input)
		require.NoError(t, err)
		require.True(t, matched)
		require.Equal(t, "test output", result)
	}

	_, matched, err := pgxspecial.ExecuteSpecialCommand(t.Context(), nil, "\\TESTCMD")
	require.ErrorContains(t, err, "unknown command")
	require.True(t, matched)

	result, matched, err := pgxspecial.ExecuteSpecialCommand(t.Context(), nil, "SELECT 1;")
	require.NoError(t, err)
	require.False(t, matched)
	require.Nil(t, result)
}
