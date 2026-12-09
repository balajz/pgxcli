package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDirectoryArgument(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		raw     string
		want    string
		wantErr string
	}{
		{name: "relative", raw: "migrations", want: "migrations"},
		{name: "parent", raw: "../sql", want: "../sql"},
		{name: "single quoted", raw: `'directory with spaces'`, want: "directory with spaces"},
		{name: "double quoted", raw: `"directory with spaces"`, want: "directory with spaces"},
		{name: "unquoted whitespace", raw: "directory with spaces", wantErr: "quote paths containing whitespace"},
		{name: "unterminated single quote", raw: `'migrations`, wantErr: "unterminated quoted path"},
		{name: "unterminated double quote", raw: `"migrations`, wantErr: "unterminated quoted path"},
		{name: "text after closing quote", raw: `'migrations' extra`, wantErr: "unexpected text after quoted path"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseDirectoryArgument(testCase.raw)
			if testCase.wantErr != "" {
				require.ErrorContains(t, err, testCase.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, testCase.want, got)
		})
	}
}

// os.Chdir is process-wide; keep this test serial and restore the original directory.
func TestChangeWorkingDirectory(t *testing.T) {
	originalDirectory, err := os.Getwd()
	require.NoError(t, err)
	root := t.TempDir()
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(originalDirectory))
	})

	home := filepath.Join(root, "home")
	quotedTarget := filepath.Join(root, "directory with spaces")
	tildeTarget := filepath.Join(home, "migrations")
	require.NoError(t, os.Mkdir(home, 0o755))
	require.NoError(t, os.Mkdir(quotedTarget, 0o755))
	require.NoError(t, os.Mkdir(tildeTarget, 0o755))
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	t.Run("local command dispatch", func(t *testing.T) {
		require.NoError(t, os.Chdir(root))
		msg := newTestCLI(t).execute(t.Context(), `\cd "`+quotedTarget+`"`)()
		assert.IsType(t, ui.ReadyMsg{}, msg)
		assertWorkingDirectory(t, quotedTarget)
	})

	t.Run("quoted absolute path", func(t *testing.T) {
		require.NoError(t, os.Chdir(root))
		require.NoError(t, changeWorkingDirectory(`"`+quotedTarget+`"`))
		assertWorkingDirectory(t, quotedTarget)
	})

	t.Run("home by default", func(t *testing.T) {
		require.NoError(t, os.Chdir(root))
		require.NoError(t, changeWorkingDirectory(""))
		assertWorkingDirectory(t, home)
	})

	t.Run("tilde path", func(t *testing.T) {
		require.NoError(t, os.Chdir(root))
		require.NoError(t, changeWorkingDirectory("~/migrations"))
		assertWorkingDirectory(t, tildeTarget)
	})

	t.Run("missing path", func(t *testing.T) {
		require.NoError(t, os.Chdir(root))
		err := changeWorkingDirectory("missing")
		require.ErrorContains(t, err, `change directory to "missing"`)
		assertWorkingDirectory(t, root)
	})
}

func assertWorkingDirectory(t *testing.T, want string) {
	t.Helper()

	got, err := os.Getwd()
	require.NoError(t, err)
	gotInfo, err := os.Stat(got)
	require.NoError(t, err)
	wantInfo, err := os.Stat(want)
	require.NoError(t, err)
	assert.True(t, os.SameFile(gotInfo, wantInfo), "working directory = %q, want %q", got, want)
}
