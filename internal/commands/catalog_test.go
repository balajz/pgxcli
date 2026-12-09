package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCatalogRejectsAliasCollisions(t *testing.T) {
	first := Definition{Name: "\\first", Aliases: []string{"\\same"}, FoldCase: true}
	second := Definition{Name: "\\SAME"}
	for _, definitions := range [][]Definition{{first, second}, {second, first}} {
		_, err := New(definitions)
		require.ErrorContains(t, err, "duplicate command name or alias")
	}
}

func TestCatalogCompletesInOrderWithLimit(t *testing.T) {
	catalog, err := New([]Definition{
		{Name: "\\dt", AllowPlus: true},
		{Name: "\\dT", AllowPlus: true},
		{Name: "\\dn"},
	})
	require.NoError(t, err)

	names, _ := catalog.Complete("\\d", 2)
	assert.Equal(t, []string{"\\dT", "\\dn"}, names)
	names, _ = catalog.Complete("\\dt+", 2)
	assert.Equal(t, []string{"\\dt+"}, names)
	definition, found := catalog.Lookup("\\dT")
	require.True(t, found)
	assert.Equal(t, "\\dT", definition.Name)
}

func TestSplitPreservesQuotedArguments(t *testing.T) {
	name, arguments := Split("\\cd\t\"directory with spaces\"  ")
	assert.Equal(t, "\\cd", name)
	assert.Equal(t, "\"directory with spaces\"", arguments)

	name, arguments = Split("\\q")
	assert.Equal(t, "\\q", name)
	assert.Empty(t, arguments)
}
