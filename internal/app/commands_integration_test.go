//go:build integration

package app

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestCatalogCommandOutput(t *testing.T) {
	cli := newTestCLI(t)
	connector, err := database.NewPGConnectorFromConnString(catalogTestDSN(t))
	require.NoError(t, err)
	require.NoError(t, cli.client.Connect(t.Context(), connector))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, cli.client.Close(ctx))
	})

	// Closing the connection rolls back the fixtures on an externally supplied server too.
	for _, sql := range []string{
		"BEGIN",
		"CREATE EXTENSION IF NOT EXISTS hstore",
		"CREATE TEMP TABLE pgxcli_output_fixture (id int)",
	} {
		rows, err := cli.client.Query(t.Context(), sql)
		require.NoError(t, err)
		rows.Close()
		require.NoError(t, rows.Err())
	}

	recorder := cli.Printer.(*outputRecorder)
	run := func(input string) string {
		t.Helper()
		recorder.output = ""
		require.IsType(t, ui.ExecCmdMsg{}, cli.execute(t.Context(), input)())
		require.Contains(t, recorder.output, "Time ", input)
		return recorder.output
	}

	tables := run("\\dt pgxcli_output_*")
	for _, text := range []string{"schema", "name", "type", "owner", "pgxcli_output_fixture"} {
		assert.Contains(t, strings.ToLower(tables), text)
	}
	verbose := strings.ToLower(run("\\dt+ pgxcli_output_*"))
	assert.Contains(t, verbose, "size")
	assert.Contains(t, verbose, "description")

	empty := strings.ToLower(run("\\dt pgxcli_output_fixture_missing"))
	assert.Contains(t, empty, "owner")
	assert.NotContains(t, empty, "pgxcli_output_fixture")

	extensions := strings.ToLower(run("\\dx plpg*"))
	assert.Contains(t, extensions, "version")
	assert.Contains(t, extensions, "plpgsql")
	assert.NotContains(t, extensions, "hstore")

	details := run("\\dx+")
	hstore := strings.Index(details, "hstore\n")
	plpgsql := strings.Index(details, "\nplpgsql\n")
	require.GreaterOrEqual(t, hstore, 0)
	require.Greater(t, plpgsql, hstore)
	assert.Contains(t, strings.ToLower(details[hstore:plpgsql]), "object description")
	assert.Contains(t, details[plpgsql:], "function plpgsql_call_handler()")

	filtered := run("\\dx+ plpgsql")
	assert.Contains(t, filtered, "function plpgsql_call_handler()")
	assert.NotContains(t, filtered, "hstore")
	assert.Contains(t, run("\\dx+ pgxcli_missing_extension"), "No matching extensions.")
}

func catalogTestDSN(t *testing.T) string {
	t.Helper()
	if dsn := os.Getenv("PGXCLI_TEST_DSN"); dsn != "" {
		return dsn
	}

	container, err := postgres.Run(t.Context(), "postgres:15-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(15*time.Second),
		),
	)
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)
	dsn, err := container.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err)
	return dsn
}
