// Package app is the application layer.
//
// It orchestrates the repl loop, command routing, result handling and history management.
// custom commands and edit command buffer are also handled here.
package app

import (
	"context"
	"log/slog"
	"os"
	"sync"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/cliio"
	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/internal/config"
	"github.com/balajz/pgxcli/internal/database"
	"github.com/balajz/pgxcli/internal/parser"
	"github.com/balajz/pgxcli/internal/perrors"
)

// Application defines the interface for the main application logic.
type Application interface {
	// Start starts the main repl loop, reading input, executing commands and printing results until the user exits.
	Start(ctx context.Context) error

	// Close performs saving history before exiting.
	Close() error
}

// pgxCLI is the main implementation of the Application interface.
type pgxCLI struct {
	model       *ui.Model
	program     *tea.Program
	Printer     cliio.Printer
	config      *config.Config
	logger      *slog.Logger
	client      *database.Client
	completions completionCache
	commands    *commands.Catalog
	queryBuffer commands.QueryBuffer

	version string
}

func New(cfg *config.Config, printer cliio.Printer, logger *slog.Logger, client *database.Client, version string) (Application, error) {
	p := &pgxCLI{config: cfg, logger: logger, Printer: printer, client: client, version: version}
	catalog, err := newCommandCatalog(client, &p.queryBuffer)
	if err != nil {
		return nil, err
	}
	p.commands = catalog
	return p, nil
}

func (p *pgxCLI) execute(ctx context.Context, query string) tea.Cmd {
	p.logger.Debug("received command", "command_length", len(query))

	return func() tea.Msg {
		if err := ctx.Err(); err != nil {
			return p.commandError(err)
		}
		input := parser.ParseInput(query)
		if input.Meta != "" {
			p.queryBuffer.Pending = input.SQL
			return p.executeMeta(ctx, input.Meta)
		}
		p.queryBuffer.Pending = ""
		return p.runQuery(ctx, input.SQL)
	}
}

func (p *pgxCLI) Start(ctx context.Context) error {
	p.printBanner(p.version)
	ctx, stop := context.WithCancel(ctx)
	var foreground sync.Mutex
	defer func() {
		stop()
		// Bubble Tea can exit while a command is still returning its rows.
		// Wait before the CLI closes the foreground database connection.
		foreground.Lock()
		defer foreground.Unlock()
		p.completions.stop()
	}()
	executeFunc := func(query string) (tea.Cmd, context.CancelFunc) {
		commandCtx, interrupt := context.WithCancel(ctx)
		return func() tea.Msg {
			defer interrupt()
			foreground.Lock()
			defer foreground.Unlock()
			if ctx.Err() != nil {
				return nil
			}
			return p.execute(commandCtx, query)()
		}, interrupt
	}

	initialPrefix := p.client.ParsePrompt(p.config.Main.Prompt)
	m, err := ui.New(
		initialPrefix,
		p.config.Main.HistoryFile,
		string(p.config.Main.Style),
		p.version,
		executeFunc,
		p.getCompletions(),
	)
	if err != nil {
		return err
	}

	p.model = m
	p.program = tea.NewProgram(p.model, tea.WithContext(ctx))

	p.refreshCompletions()
	if _, err := p.program.Run(); err != nil {
		return perrors.Wrap(
			err,
			perrors.WithMessage("failed to start UI"),
		)
	}

	return nil
}

func (p *pgxCLI) printBanner(version string) {
	lipgloss.Fprint(os.Stdout, ui.Banner(version)+"\n")
}

func (p *pgxCLI) nextPrompt() tea.Cmd {
	ready := ui.ReadyMsg{Prefix: p.client.ParsePrompt(p.config.Main.Prompt), PendingSQL: p.queryBuffer.Pending}
	return func() tea.Msg { return ready }
}

func (p *pgxCLI) withPrompt(cmds ...tea.Cmd) tea.Cmd {
	all := make([]tea.Cmd, len(cmds)+1)
	copy(all, cmds)
	all[len(cmds)] = p.nextPrompt()
	return tea.Sequence(all...)
}

func (p *pgxCLI) printViaPager(str string) tea.Cmd {
	if p.Printer.ShouldUsePager(str) {
		cmd, ok := cliio.PagerCmd(str)
		if !ok {
			return ui.PrintCmd(str, ui.DefaultStyles().AppOutput)
		}
		return ui.ShowPagerCmd(cmd)
	}

	return ui.PrintCmd(str, ui.DefaultStyles().AppOutput)
}

func (p *pgxCLI) printError(err error) tea.Cmd {
	return ui.PrintErrCmd(err, ui.DefaultStyles().ErrorOutput)
}

func (p *pgxCLI) Close() error {
	p.logger.Info("closing application and saving history")
	if p.model != nil {
		return p.model.Close()
	}
	return nil
}
