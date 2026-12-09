package app

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/pgxspecial"
)

func newCommandCatalog() (*commands.Catalog, error) {
	var catalog *commands.Catalog
	definitions := []commands.Definition{
		{
			Name: "\\?", Usage: "\\?", Description: "Show available backslash commands.",
			Run: func(args string) (commands.Result, error) {
				if args != "" {
					return commands.Result{}, fmt.Errorf("usage: \\?")
				}
				return commands.Result{Text: catalog.Help()}, nil
			},
		},
		{
			Name: "\\q", Usage: "\\q", Description: "Quit pgxcli.",
			Aliases: []string{"\\quit", "\\exit"}, FoldCase: true, AllowPlus: true,
			Run: func(string) (commands.Result, error) {
				return commands.Result{Action: commands.Quit}, nil
			},
		},
		{
			Name: "\\cd", Usage: "\\cd [directory]", Description: "Change the current working directory.",
			CompleteArguments: completeDirectory,
			Run: func(args string) (commands.Result, error) {
				return commands.Result{}, changeWorkingDirectory(args)
			},
		},
		{
			Name: "\\clear", Usage: "\\clear", Description: "Clear the terminal screen.",
			Run: func(args string) (commands.Result, error) {
				if args != "" {
					return commands.Result{}, fmt.Errorf("usage: \\clear")
				}
				return commands.Result{Action: commands.Clear}, nil
			},
		},
	}
	for _, legacy := range pgxspecial.Definitions() {
		if !strings.HasPrefix(legacy.Cmd, "\\") {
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

	result, err := definition.Run(args)
	if err != nil {
		return p.commandError(fmt.Errorf("%s: %w", definition.Name, err))
	}
	return p.presentCommand(result)
}

func (p *pgxCLI) commandError(err error) tea.Msg {
	return ui.ExecCmdMsg{Cmd: p.withPrompt(p.printError(err))}
}

func (p *pgxCLI) presentCommand(result commands.Result) tea.Msg {
	switch result.Action {
	case commands.Quit:
		return ui.QuitRequestMsg{}
	case commands.Clear:
		return ui.ExecCmdMsg{Cmd: p.withPrompt(tea.ClearScreen)}
	}
	if result.Text != "" {
		return ui.ExecCmdMsg{Cmd: p.withPrompt(p.printViaPager(result.Text))}
	}
	return p.nextPrompt()()
}
