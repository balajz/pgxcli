package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/balajz/pgxcli/internal/app/renderer"
	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/internal/pgcatalog"
	"github.com/balajz/pgxcli/pgxspecial"
)

func newCommandCatalog(db pgcatalog.Queryer, buffer *commands.QueryBuffer) (*commands.Catalog, error) {
	var catalog *commands.Catalog
	definitions := []commands.Definition{
		{
			Name: "\\?", Usage: "\\?", Description: "Show available backslash commands.",
			Run: func(_ context.Context, input commands.Invocation) (commands.Result, error) {
				if input.Arguments != "" {
					return commands.Result{}, fmt.Errorf("usage: \\?")
				}
				return commands.Result{Sections: []commands.Section{{Text: catalog.Help()}}}, nil
			},
		},
		{
			Name: "\\q", Usage: "\\q", Description: "Quit pgxcli.",
			Aliases: []string{"\\quit", "\\exit"}, FoldCase: true, AllowPlus: true,
			Run: func(context.Context, commands.Invocation) (commands.Result, error) {
				return commands.Result{Action: commands.Quit}, nil
			},
		},
		{
			Name: "\\cd", Usage: "\\cd [directory]", Description: "Change the current working directory.",
			CompleteArguments: completeDirectory,
			Run: func(_ context.Context, input commands.Invocation) (commands.Result, error) {
				return commands.Result{}, changeWorkingDirectory(input.Arguments)
			},
		},
		{
			Name: "\\clear", Usage: "\\clear", Description: "Clear the terminal screen.",
			Run: func(_ context.Context, input commands.Invocation) (commands.Result, error) {
				if input.Arguments != "" {
					return commands.Result{}, fmt.Errorf("usage: \\clear")
				}
				return commands.Result{Action: commands.Clear}, nil
			},
		},
	}
	definitions = append(definitions, commands.QueryBufferDefinitions(buffer)...)
	catalogCommands := commands.CatalogDefinitions(db)
	definitions = append(definitions, catalogCommands...)
	for _, legacy := range pgxspecial.Definitions() {
		if !strings.HasPrefix(legacy.Cmd, "\\") {
			continue
		}
		// PGX Special retains its public registrations for migrated commands.
		if slices.ContainsFunc(catalogCommands, func(def commands.Definition) bool { return def.Name == legacy.Cmd }) {
			continue
		}
		definitions = append(definitions, commands.Definition{
			Name: legacy.Cmd, Aliases: legacy.Alias, Usage: legacy.Syntax,
			Description: legacy.Description, FoldCase: !legacy.CaseSensitive,
			AllowPlus: true,
		})
	}

	var err error
	catalog, err = commands.New(definitions)
	return catalog, err
}

func (p *pgxCLI) executeMeta(ctx context.Context, input string) tea.Msg {
	if strings.ContainsAny(input, "\r\n") {
		return p.commandError(fmt.Errorf("submit one backslash command at a time"))
	}
	token, args := commands.Split(input)
	name := strings.TrimSuffix(token, "+")
	definition, found := p.commands.Lookup(name)
	if !found {
		return p.commandError(fmt.Errorf("unknown command: %s", token))
	}

	verbose := token != name
	if verbose && !definition.AllowPlus {
		return p.commandError(fmt.Errorf("unknown command: %s", token))
	}
	if definition.Run == nil {
		// The adapter forwards the canonical name and preserves the legacy suffix.
		legacyInput := definition.Name
		if verbose {
			legacyInput += "+"
		}
		if args != "" {
			legacyInput += " " + args
		}
		return p.runMeta(ctx, legacyInput)
	}

	start := time.Now()
	result, err := definition.Run(ctx, commands.Invocation{Arguments: args, Verbose: verbose})
	if err != nil {
		return p.commandError(fmt.Errorf("%s: %w", definition.Name, err))
	}
	if result.Query != nil {
		if result.Query.Interval != 0 {
			return p.runWatch(ctx, *result.Query)
		}
		return p.runQuery(ctx, result.Query.SQL)
	}
	var timing string
	if definition.ShowTiming {
		timing = formatCommandTime(time.Since(start))
	}
	return p.presentCommand(result, timing)
}

func (p *pgxCLI) commandError(err error) tea.Msg {
	return ui.ExecCmdMsg{Cmd: p.withPrompt(p.printError(err))}
}

func (p *pgxCLI) presentCommand(result commands.Result, timing string) tea.Msg {
	switch result.Action {
	case commands.Quit:
		return ui.QuitRequestMsg{}
	case commands.Clear:
		return ui.ExecCmdMsg{Cmd: p.withPrompt(tea.ClearScreen)}
	}
	if len(result.Sections) == 0 {
		return p.nextPrompt()()
	}
	output, err := renderer.CommandOutput(result.Sections, p.config)
	if err != nil {
		return p.commandError(err)
	}
	if timing != "" {
		output = strings.TrimRight(output, "\n") + "\n" + timing
	}
	return ui.ExecCmdMsg{Cmd: p.withPrompt(p.printViaPager(strings.TrimRight(output, "\n")))}
}
