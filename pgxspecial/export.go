package pgxspecial

import (
	"sort"
	"strings"
)

// Export returns a list of all registered commands.
func Export() []CommandExport {
	var cmds []CommandExport
	for key, cmd := range commandRegistry {
		// key contains the command name with the alias
		// \quit, '\q, \exit has the same command, only differs by key/alias
		cmd := New(key, cmd.Syntax, cmd.Description)
		cmds = append(cmds, cmd)
	}
	return cmds
}

// Definitions returns a snapshot of the registered commands and their aliases.
func Definitions() []SpecialCommandRegistry {
	byName := make(map[string]*SpecialCommandRegistry)
	for key, command := range commandRegistry {
		name := command.Cmd
		if !command.CaseSensitive {
			name = strings.ToLower(name)
		}
		def := byName[name]
		if def == nil {
			def = &SpecialCommandRegistry{
				Cmd: name, Syntax: command.Syntax, Description: command.Description,
				CaseSensitive: command.CaseSensitive, Handler: command.Handler,
			}
			byName[name] = def
		}
		if key != name {
			def.Alias = append(def.Alias, key)
		}
	}

	definitions := make([]SpecialCommandRegistry, 0, len(byName))
	for _, def := range byName {
		sort.Strings(def.Alias)
		definitions = append(definitions, *def)
	}
	return definitions
}
