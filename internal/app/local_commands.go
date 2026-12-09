package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func parseDirectoryArgument(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}

	quote := raw[0]
	if quote == '\'' || quote == '"' {
		closingQuote := strings.IndexByte(raw[1:], quote)
		if closingQuote == -1 {
			return "", errors.New("unterminated quoted path")
		}
		closingQuote++
		if strings.TrimSpace(raw[closingQuote+1:]) != "" {
			return "", errors.New("unexpected text after quoted path")
		}
		return raw[1:closingQuote], nil
	}

	if strings.ContainsFunc(raw, unicode.IsSpace) {
		return "", errors.New("quote paths containing whitespace")
	}

	return raw, nil
}

func expandHomeDirectory(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~\`) {
		return path, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	if path == "~" {
		return home, nil
	}

	return filepath.Join(home, path[2:]), nil
}

func changeWorkingDirectory(raw string) error {
	path := "~"
	if strings.TrimSpace(raw) != "" {
		var err error
		path, err = parseDirectoryArgument(raw)
		if err != nil {
			return err
		}
	}

	expandedPath, err := expandHomeDirectory(path)
	if err != nil {
		return err
	}
	// \cd changes the process working directory for later local path operations.
	if err := os.Chdir(expandedPath); err != nil {
		return fmt.Errorf("change directory to %q: %w", path, err)
	}

	return nil
}
