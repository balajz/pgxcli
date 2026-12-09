package app

import (
	"io"
	"log/slog"
	"testing"

	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/cliio"
	"github.com/balajz/pgxcli/internal/config"
	"github.com/balajz/pgxcli/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type outputRecorder struct {
	cliio.Printer
	output string
}

func (r *outputRecorder) ShouldUsePager(output string) bool {
	r.output = output
	return false
}

func newTestCLI(t *testing.T) *pgxCLI {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := database.New(logger)
	app, err := New(&config.Config{}, &outputRecorder{}, logger, client, "test")
	require.NoError(t, err)
	return app.(*pgxCLI)
}

func TestCommandDispatchWithoutConnection(t *testing.T) {
	cli := newTestCLI(t)
	for _, input := range []string{"\\q", "\\quit", "\\exit", "\\QUIT", "\\q+"} {
		assert.IsType(t, ui.QuitRequestMsg{}, cli.execute(t.Context(), input)(), input)
	}

	assert.IsType(t, ui.ExecCmdMsg{}, cli.execute(t.Context(), "\\clear")())
	assert.IsType(t, ui.ExecCmdMsg{}, cli.execute(t.Context(), "\\unknown")())
	assert.IsType(t, ui.ExecCmdMsg{}, cli.execute(t.Context(), "\\cd+")())
}

func TestHelpListsLocalAndLegacyCommands(t *testing.T) {
	cli := newTestCLI(t)
	assert.IsType(t, ui.ExecCmdMsg{}, cli.execute(t.Context(), "\\?")())

	output := cli.Printer.(*outputRecorder).output
	for _, entry := range []string{"\\?", "\\q", "\\exit", "\\quit", "\\clear", "\\cd [directory]", "\\dt[+] [pattern]", "\\dx [pattern]", "\\dx+ [extension]"} {
		assert.Contains(t, output, entry)
	}
	assert.NotContains(t, output, "DESCRIBE [pattern]")
}

func TestQueryBufferPrintAndReset(t *testing.T) {
	cli := newTestCLI(t)
	recorder := cli.Printer.(*outputRecorder)
	cli.execute(t.Context(), "SELECT 42\n\\p")()
	assert.Equal(t, "SELECT 42", recorder.output)
	assert.Equal(t, "SELECT 42", cli.nextPrompt()().(ui.ReadyMsg).PendingSQL)

	ready := cli.execute(t.Context(), "SELECT 42\n\\r")()
	assert.Equal(t, ui.ReadyMsg{Prefix: cli.client.ParsePrompt(cli.config.Main.Prompt)}, ready)
	cli.execute(t.Context(), "\\p")()
	assert.Contains(t, recorder.output, "buffer is empty")
}
