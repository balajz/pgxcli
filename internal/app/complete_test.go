package app

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/balajz/bubbline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompleteMetaCommandIncludesChangeDirectory(t *testing.T) {
	t.Parallel()

	completions, handled := completeMetaAtEnd(t, `\c`)
	require.True(t, handled)
	require.NotNil(t, completions)
	assert.Contains(t, completionReplacements(completions), `\cd`)
}

func TestCompleteChangeDirectory(t *testing.T) {
	originalDirectory, err := os.Getwd()
	require.NoError(t, err)
	root := t.TempDir()
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(originalDirectory))
	})

	require.NoError(t, os.Mkdir(filepath.Join(root, "alpha"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(root, "alpha", "nested"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(root, "two words"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(root, ".hidden"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "alpha.sql"), nil, 0o600))
	require.NoError(t, os.Chdir(root))
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)

	t.Run("relative path", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd al`)
		require.True(t, handled)
		require.NotNil(t, completions)
		assert.Equal(t, []string{"alpha" + string(os.PathSeparator)}, completionReplacements(completions))
	})

	t.Run("nested path", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd alpha/n`)
		require.True(t, handled)
		require.NotNil(t, completions)
		assert.Equal(t, []string{"alpha/nested/"}, completionReplacements(completions))
	})

	t.Run("tilde path", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd ~/al`)
		require.True(t, handled)
		require.NotNil(t, completions)
		assert.Equal(t, []string{"~/alpha/"}, completionReplacements(completions))
	})

	t.Run("tilde root", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd ~`)
		require.True(t, handled)
		require.NotNil(t, completions)
		assert.Equal(t, []string{"~" + string(os.PathSeparator)}, completionReplacements(completions))
	})

	t.Run("quoted path", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd "two`)
		require.True(t, handled)
		require.NotNil(t, completions)
		assert.Equal(t, []string{`"two words` + string(os.PathSeparator) + `"`}, completionReplacements(completions))
	})

	t.Run("adds quotes when needed", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd two`)
		require.True(t, handled)
		require.NotNil(t, completions)
		assert.Equal(t, []string{`'two words` + string(os.PathSeparator) + `'`}, completionReplacements(completions))
	})

	t.Run("filters files and hidden directories", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd `)
		require.True(t, handled)
		require.NotNil(t, completions)
		replacements := completionReplacements(completions)
		assert.Contains(t, replacements, "alpha"+string(os.PathSeparator))
		assert.NotContains(t, replacements, "alpha.sql")
		assert.NotContains(t, replacements, ".hidden"+string(os.PathSeparator))
	})

	t.Run("shows explicitly requested hidden directories", func(t *testing.T) {
		completions, handled := completeMetaAtEnd(t, `\cd .`)
		require.True(t, handled)
		require.NotNil(t, completions)
		assert.Contains(t, completionReplacements(completions), ".hidden"+string(os.PathSeparator))
	})
}

func TestCompleteMetaCommandWithoutArgumentCompleter(t *testing.T) {
	t.Parallel()

	testCases := []string{
		"select 1",
		`\clear `,
		`\c database`,
		`\connect database`,
		`\cdx `,
	}

	for _, input := range testCases {
		completions, handled := completeMetaAtEnd(t, input)
		assert.Equal(t, input != "select 1", handled, input)
		assert.Nil(t, completions, input)
	}
}

func completeMetaAtEnd(t *testing.T, input string) (bubbline.Completions, bool) {
	t.Helper()
	catalog := newTestCLI(t).commands
	return completeMetaCommand(
		catalog,
		[][]rune{[]rune(input)},
		0,
		utf8.RuneCountInString(input),
		maxCompletions,
	)
}

func completionReplacements(completions bubbline.Completions) []string {
	var replacements []string
	for category := 0; category < completions.NumCategories(); category++ {
		for entryIndex := 0; entryIndex < completions.NumEntries(category); entryIndex++ {
			entry := completions.Entry(category, entryIndex)
			replacements = append(replacements, completions.Candidate(entry).Replacement())
		}
	}
	return replacements
}

func TestCompleteQueryBufferCommandAfterSQL(t *testing.T) {
	catalog := newTestCLI(t).commands
	input := [][]rune{[]rune("SELECT 42"), []rune("\\w")}
	got, handled := completeMetaCommand(catalog, input, 1, 2, maxCompletions)
	require.True(t, handled)
	require.Equal(t, []string{"\\watch"}, completionReplacements(got))

	input[0] = []rune("SELECT $$42")
	_, handled = completeMetaCommand(catalog, input, 1, 2, maxCompletions)
	require.False(t, handled)
}
