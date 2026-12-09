//go:build integration

package app

import (
	"context"
	"testing"
	"time"

	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/internal/database"
	"github.com/stretchr/testify/require"
)

func TestQueryBufferExecution(t *testing.T) {
	cli := newTestCLI(t)
	connector, err := database.NewPGConnectorFromConnString(catalogTestDSN(t))
	require.NoError(t, err)
	require.NoError(t, cli.client.Connect(t.Context(), connector))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, cli.client.Close(ctx))
	})

	cli.execute(t.Context(), "CREATE TEMP TABLE pgxcli_buffer (id int); -- trail")()
	cli.execute(t.Context(), "INSERT INTO pgxcli_buffer VALUES (1)\n\\g")()
	cli.execute(t.Context(), "\\g")()
	require.EqualValues(t, 2, sessionInt(t, cli, "SELECT count(*) FROM pgxcli_buffer"))

	msg := cli.execute(t.Context(), "INSERT INTO pgxcli_buffer VALUES (1)\n\\watch 0.001 count=2")()
	require.IsType(t, ui.ReadyMsg{}, msg)
	require.EqualValues(t, 4, sessionInt(t, cli, "SELECT count(*) FROM pgxcli_buffer"))

	// The first watch result is emitted before waiting. Cancel from the sink
	// and verify another statement does not run during the interval.
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	definition, found := cli.commands.Lookup("\\watch")
	require.True(t, found)
	parsed, runErr := definition.Run(ctx, commands.Invocation{Arguments: "10"})
	require.NoError(t, runErr)
	require.NotNil(t, parsed.Query)
	require.NoError(t, cli.watchStatement(ctx, parsed.Query.SQL, *parsed.Query, func(output string) {
		require.Contains(t, output, "INSERT 0 1")
		cancel()
	}))
	require.EqualValues(t, 5, sessionInt(t, cli, "SELECT count(*) FROM pgxcli_buffer"))
}
