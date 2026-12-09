package app

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/internal/parser"
)

func (p *pgxCLI) runWatch(ctx context.Context, request commands.QueryRequest) tea.Msg {
	statements := parser.SplitSQLStatements(request.SQL)
	if len(statements) != 1 || statements[0] == ";" {
		p.queryBuffer.Pending = request.SQL
		return p.commandError(fmt.Errorf("\\watch requires one SQL statement"))
	}
	err := p.watchStatement(ctx, statements[0], request, func(output string) {
		if p.program != nil {
			p.program.Send(ui.PrintCmd(output, ui.DefaultStyles().AppOutput)())
		}
	})
	if err != nil {
		return p.commandError(err)
	}
	return p.nextPrompt()()
}

func (p *pgxCLI) watchStatement(ctx context.Context, sql string, request commands.QueryRequest, emit func(string)) error {
	for n := 1; ctx.Err() == nil; n++ {
		start := time.Now()
		output, err := p.executeStatement(ctx, sql)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		emit(fmt.Sprintf("%s (every %s)\n%s", start.Format(time.DateTime), request.Interval, output))
		if n == request.Count {
			break
		}
		timer := time.NewTimer(request.Interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
	return nil
}
