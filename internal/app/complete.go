package app

import (
	"sort"
	"strings"
	"unicode"

	"github.com/balajz/bubbline"
	"github.com/balajz/bubbline/computil"
	"github.com/balajz/bubbline/editline"
	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxls/pkg/engine"
	"github.com/balajz/pgxls/pkg/types"
)

const maxCompletions = 8

//nolint:gocyclo
func (p *pgxCLI) getCompletions() bubbline.AutoCompleteFn {
	go func() {
		err := p.client.Cache(p.compWorker)
		if err != nil {
			p.logger.Error("error caching database schema for completions", "error", err)
			p.logger.Debug("continuing with keyword completions")
		}
		p.logger.Debug("completion cache is ready")
	}()

	compEngine := engine.NewCompleter(p.compWorker.Cache())

	return func(v [][]rune, line, col int) (msg string, comps bubbline.Completions) {
		if comps, handled := completeMetaCommand(p.commands, v, line, col, maxCompletions); handled {
			return "", comps
		}

		sql, _ := computil.Flatten(v, line, col)
		word, wstart, wend := computil.FindWord(v, line, col)

		compEngine.DBCache = p.compWorker.Cache()

		items, err := compEngine.Complete(sql, line, col, true)
		if err != nil || len(items) == 0 {
			return "", nil
		}

		if lastDot := strings.LastIndex(word, "."); lastDot != -1 {
			wstart += lastDot + 1
		}

		compByCategory := make(map[string][]compCandidate)
		for _, row := range items {

			category := "others"

			switch row.Kind {
			case types.KeywordCompletion:
				category = "keywords"
			case types.FunctionCompletion:
				category = "functions"
			case types.ClassCompletion:
				category = "tables"
			case types.FieldCompletion:
				category = "columns"
			case types.ModuleCompletion:
				category = "schemas"
			case types.SnippetCompletion:
				category = "snippets"
			}

			docs := ""
			if row.Documentation != nil {
				docs = row.Documentation.Value
			}

			compByCategory[category] = append(compByCategory[category], compCandidate{
				completion: row.Label,
				desc:       row.Detail,
				moveRight:  wend - col,
				deleteLeft: wend - wstart,
				docs:       docs,
			})

		}

		if len(compByCategory) == 0 {
			return msg, comps
		}

		limitCandidate(compByCategory, maxCompletions)

		categories := make([]string, 0, len(compByCategory))
		for k := range compByCategory {
			categories = append(categories, k)
		}
		sort.Strings(categories)
		comps = &completions{
			categories:  categories,
			compEntries: compByCategory,
		}
		return msg, comps
	}
}

func completeMetaCommand(catalog *commands.Catalog, input [][]rune, line, col, limit int) (bubbline.Completions, bool) {
	if len(input) != 1 || line != 0 || col <= 0 || col > len(input[0]) {
		return nil, false
	}
	current := input[0]
	name, _ := commands.Split(string(current))
	if !strings.HasPrefix(name, "\\") {
		return nil, false
	}

	nameEnd := len([]rune(name))
	if col <= nameEnd {
		names, descriptions := catalog.Complete(string(current[:col]), limit)
		if len(names) == 0 {
			return nil, true
		}
		return editline.SimpleWordsCompletionWithDescriptions(
			names, descriptions, "commands", col, 0, nameEnd,
		), true
	}

	def, ok := catalog.Lookup(name)
	if !ok || def.CompleteArguments == nil {
		return nil, true
	}
	start := nameEnd
	for start < len(current) && unicode.IsSpace(current[start]) {
		start++
	}
	if col < start {
		return nil, true
	}
	words, descriptions := def.CompleteArguments(string(current[start:col]), limit)
	if len(words) == 0 {
		return nil, true
	}
	return editline.SimpleWordsCompletionWithDescriptions(
		words, descriptions, "arguments", col, start, len(current),
	), true
}

// https://github.com/cockroachdb/cockroach/blob/refs/heads/master/pkg/cli/clisqlshell/complete.go

// completions is the interface between the shell and the bubbline
// completion infra.
type completions struct {
	categories  []string
	compEntries map[string][]compCandidate
}

var _ bubbline.Completions = (*completions)(nil)

// NumCategories is part of the bubbline.Completions interface.
func (c *completions) NumCategories() int { return len(c.categories) }

// CategoryTitle is part of the bubbline.Completions interface.
func (c *completions) CategoryTitle(cIdx int) string { return c.categories[cIdx] }

// NumEntries is part of the bubbline.Completions interface.
func (c *completions) NumEntries(cIdx int) int { return len(c.compEntries[c.categories[cIdx]]) }

// Entry is part of the bubbline.Completions interface.
func (c *completions) Entry(cIdx, eIdx int) bubbline.Entry {
	return &c.compEntries[c.categories[cIdx]][eIdx]
}

// Candidate is part of the bubbline.Completions interface.
func (c *completions) Candidate(e bubbline.Entry) bubbline.Candidate { return e.(*compCandidate) }

// compCandidate represents one completion candidate.
type compCandidate struct {
	completion string
	desc       string
	moveRight  int
	deleteLeft int
	docs       string
}

var _ bubbline.Entry = (*compCandidate)(nil)

// Title is part of the bubbline.Entry interface.
func (c *compCandidate) Title() string { return c.completion }

// Description is part of the bubbline.Entry interface.
func (c *compCandidate) Description() string { return c.desc }

// Replacement is part of the bubbline.Candidate interface.
func (c *compCandidate) Replacement() string { return c.completion }

// MoveRight is part of the bubbline.Candidate interface.
func (c *compCandidate) MoveRight() int { return c.moveRight }

// DeleteLeft is part of the bubbline.Candidate interface.
func (c *compCandidate) DeleteLeft() int { return c.deleteLeft }

func (c *compCandidate) SidePanel() string { return c.docs }

func limitCandidate(comp map[string][]compCandidate, limit int) {
	for category, comps := range comp {
		if len(comps) > limit {
			comp[category] = comps[:limit]
		}
	}
}
