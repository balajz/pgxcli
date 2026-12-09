package database

import (
	"testing"

	"github.com/balajz/pgxcli/pgxspecial"
	"github.com/stretchr/testify/require"
)

func TestQuitCommandRegistration(t *testing.T) {
	for _, input := range []string{"\\q", "\\quit", "\\exit"} {
		result, matched, err := pgxspecial.ExecuteSpecialCommand(t.Context(), nil, input)
		require.NoError(t, err)
		require.True(t, matched)
		require.IsType(t, ExitAction{}, result)
	}
}

func TestHelpCommandIsUnregistered(t *testing.T) {
	_, matched, err := pgxspecial.ExecuteSpecialCommand(t.Context(), nil, "\\?")
	require.True(t, matched)
	require.EqualError(t, err, "unknown command: \\?")
}
