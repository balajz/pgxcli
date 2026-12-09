package renderer

import (
	"strings"

	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/internal/config"
)

// CommandOutput renders ordered sections for the pager or the terminal.
func CommandOutput(sections []commands.Section, cfg *config.Config) (string, error) {
	var out strings.Builder
	for i, section := range sections {
		if i > 0 {
			out.WriteByte('\n')
		}
		if section.Title != "" {
			out.WriteString(section.Title + "\n")
		}
		if section.Text != "" {
			out.WriteString(strings.TrimRight(section.Text, "\n") + "\n")
		}
		if section.Table != nil {
			data := staticData{columns: section.Table.Columns, rows: section.Table.Rows, caption: section.Footer}
			if err := Table(data, &out, cfg); err != nil {
				return "", err
			}
		} else if section.Footer != "" {
			out.WriteString(section.Footer + "\n")
		}
	}
	return out.String(), nil
}
