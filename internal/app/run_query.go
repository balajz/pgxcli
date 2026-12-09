package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/balajz/pgxcli/internal/app/renderer"
	"github.com/balajz/pgxcli/internal/app/ui"
	"github.com/balajz/pgxcli/internal/config"
	"github.com/balajz/pgxcli/internal/database"
	"github.com/balajz/pgxcli/internal/parser"
)

func (p *pgxCLI) runQuery(ctx context.Context, query string) tea.Msg {
	p.logger.Debug("executing query")
	stmts := parser.SplitSQLStatements(query)
	cmds := make([]tea.Cmd, 0, len(stmts))

StatementsLoop:
	for _, stmt := range stmts {
		if err := ctx.Err(); err != nil {
			cmds = append(cmds, p.printError(err))
			break
		}
		p.logger.Debug("parsed statement", "statement", stmt)
		if stmt == "" || stmt == ";" {
			continue
		}

		output, err := p.executeStatement(ctx, stmt)
		if err != nil {
			p.logger.Error("query execution failed", "error", err)
			cmds = append(cmds, p.printError(err))
			if ctx.Err() != nil || p.config.Main.OnError == config.OnErrorStop {
				break StatementsLoop
			}
			continue
		}
		cmds = append(cmds, p.printViaPager(output))
	}

	return ui.ExecCmdMsg{Cmd: p.withPrompt(cmds...)}
}

func (p *pgxCLI) executeStatement(ctx context.Context, sql string) (string, error) {
	p.queryBuffer.Previous = sql
	start := time.Now()
	rows, _, err := p.client.ExecuteQuery(ctx, sql, false)
	if err != nil {
		return "", err
	}
	return p.formatQueryResult(rows, time.Since(start))
}

func (p *pgxCLI) formatQueryResult(r database.Rows, execDuration time.Duration) (string, error) {
	var s strings.Builder

	cols := renderer.GetColumnStrings(r, true)
	if len(cols) > 0 {
		rowIter := renderer.NewRowIter(r, true)
		if err := renderer.TableRender(cols, rowIter, "", &s, &s, p.config); err != nil {
			r.Close() // Ensure closed on error
			return "", err
		}
	}

	// We must close the rows before reading the tag
	if closeErr := r.Close(); closeErr != nil {
		return "", closeErr
	}

	tag, err := r.Tag()
	if err != nil {
		return "", err
	}
	tagStr := tag.String()
	if tagStr == "" {
		tagStr = "OK"
	}

	output := s.String()
	if len(cols) == 0 {
		output = tagStr
	} else {
		output += tagStr
	}

	// Append timing info to the output
	timingInfo := fmt.Sprintf("\nTime %.3fs", execDuration.Seconds())
	output += timingInfo

	return output, nil
}
