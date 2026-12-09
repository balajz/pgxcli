//go:build integration

package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/config"
	"github.com/balajz/pgxcli/internal/database"
	compDB "github.com/balajz/pgxls/pkg/database"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestForegroundSessionAndCompletions(t *testing.T) {
	dsn := catalogTestDSN(t)
	connector, err := database.NewPGConnectorFromConnString(dsn)
	require.NoError(t, err)
	cli := newTestCLI(t)
	require.NoError(t, cli.client.Connect(t.Context(), connector))
	t.Cleanup(func() {
		cli.completions.stop()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, cli.client.Close(ctx))
	})

	observer, err := pgx.Connect(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, observer.Close(ctx))
	})

	t.Run("cancel during metadata refresh", func(t *testing.T) {
		cli.config.Main.OnError = config.OnErrorResume
		rows, err := cli.client.Query(t.Context(), "CREATE TEMP TABLE pgxcli_cancel_fixture (id int)")
		require.NoError(t, err)
		rows.Close()
		require.NoError(t, rows.Err())
		pid := sessionInt(t, cli, "SELECT pg_backend_pid()::bigint")
		loadMetadata := cli.client.CompletionLoader()

		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			defer close(done)
			cli.execute(ctx, "SELECT pg_sleep(15); INSERT INTO pgxcli_cancel_fixture VALUES (1);")()
		}()
		defer func() {
			cancel()
			<-done
		}()

		require.Eventually(t, func() bool {
			var sleeping bool
			err := observer.QueryRow(t.Context(),
				"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid = $1 AND wait_event = 'PgSleep')",
				pid,
			).Scan(&sleeping)
			return err == nil && sleeping
		}, 3*time.Second, 20*time.Millisecond)

		metadataResult := make(chan error, 1)
		cli.completions.refresh(func(ctx context.Context, publish func(*compDB.DBCache)) {
			metadataResult <- loadMetadata(ctx, publish)
		})
		select {
		case err := <-metadataResult:
			require.NoError(t, err)
		case <-time.After(3 * time.Second):
			t.Fatal("metadata refresh blocked while the foreground was busy")
		}
		require.Eventually(t, func() bool { return cli.completions.current() != nil }, 3*time.Second, 20*time.Millisecond)

		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("canceled query did not return")
		}
		require.Equal(t, pid, sessionInt(t, cli, "SELECT pg_backend_pid()::bigint"))
		require.Zero(t, sessionInt(t, cli, "SELECT count(*) FROM pgxcli_cancel_fixture"))
	})

	t.Run("switch invalidates previous metadata", func(t *testing.T) {
		// Use a fresh database so the test can distinguish the two snapshots.
		destination := fmt.Sprintf("pgxcli_completion_%d", time.Now().UnixNano())
		identifier := pgx.Identifier{destination}.Sanitize()
		_, err := observer.Exec(t.Context(), "CREATE DATABASE "+identifier)
		require.NoError(t, err)
		defer func() {
			// Release both the foreground and metadata connections before dropping
			// the test database, including on assertion failure.
			cli.completions.stop()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			require.NoError(t, cli.client.Close(ctx))
			_, err := observer.Exec(ctx, "DROP DATABASE "+identifier)
			require.NoError(t, err)
		}()

		cfg := observer.Config()
		cfg.Database = destination
		seed, err := pgx.ConnectConfig(t.Context(), cfg)
		require.NoError(t, err)
		_, seedErr := seed.Exec(t.Context(), "CREATE SCHEMA pgxcli_new_database")
		require.NoError(t, seed.Close(t.Context()))
		require.NoError(t, seedErr)

		require.IsType(t, ui.ExecCmdMsg{}, cli.execute(t.Context(), "\\c "+destination)())
		require.Equal(t, destination, cli.client.GetDatabase())
		require.Eventually(t, func() bool {
			snapshot := cli.completions.current()
			if snapshot == nil {
				return false
			}
			_, found := snapshot.Database("pgxcli_new_database")
			return found
		}, 3*time.Second, 20*time.Millisecond)
	})
}

func sessionInt(t *testing.T, cli *pgxCLI, sql string) int64 {
	t.Helper()
	rows, err := cli.client.Query(t.Context(), sql)
	require.NoError(t, err)
	value, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[int64])
	require.NoError(t, err)
	return value
}
