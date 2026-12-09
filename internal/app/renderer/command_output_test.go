package renderer

import (
	"strings"
	"testing"

	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/internal/config"
	"github.com/stretchr/testify/require"
)

func TestCommandOutputRendersSectionsInOrder(t *testing.T) {
	t.Parallel()

	output, err := CommandOutput([]commands.Section{
		{Text: "before tables"},
		{
			Title:  "first table",
			Table:  &commands.Table{Columns: []string{"Column"}, Rows: [][]any{{"value"}}},
			Footer: "table footer",
		},
		{
			Title: "empty table",
			Table: &commands.Table{Columns: []string{"Empty column"}},
		},
		{Text: "after tables"},
	}, &config.Config{})

	require.NoError(t, err)
	remaining := strings.Join(strings.Fields(strings.ToLower(output)), " ")
	for _, text := range []string{"before tables", "first table", "column", "value", "table footer", "empty table", "empty column", "after tables"} {
		before, after, found := strings.Cut(remaining, text)
		require.True(t, found, "%q missing after %q in %q", text, before, output)
		remaining = after
	}
}
