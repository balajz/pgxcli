package app

import (
	"sort"
	"strings"
	"unicode"

	"github.com/balajz/bubbline"
	"github.com/balajz/bubbline/computil"
	"github.com/balajz/bubbline/editline"
	"github.com/balajz/pgxcli/internal/commands"
	"github.com/balajz/pgxcli/internal/parser"
	"github.com/balajz/pgxls/pkg/engine"
	"github.com/balajz/pgxls/pkg/types"
)

const maxCompletions = 8

//nolint:gocyclo
func (p *pgxCLI) getCompletions() bubbline.AutoCompleteFn {
	return func(v [][]rune, line, col int) (msg string, comps bubbline.Completions) {
		if comps, handled := completeMetaCommand(p.commands, v, line, col, maxCompletions); handled {
			return "", comps
		}

		sql, _ := computil.Flatten(v, line, col)
		word, wstart, wend := computil.FindWord(v, line, col)

		compEngine := engine.NewCompleter(p.completions.current())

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
	current, meta, commandStart := currentMetaCommand(input, line, col)
	if meta == "" {
		return nil, false
	}
	name, _ := commands.Split(meta)
	nameEnd := commandStart + len([]rune(name))
	if col <= nameEnd {
		names, descriptions := catalog.Complete(string(current[commandStart:col]), limit)
		if len(names) == 0 {
			return nil, true
		}
		return editline.SimpleWordsCompletionWithDescriptions(
			names, descriptions, "commands", col, commandStart, nameEnd,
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

func currentMetaCommand(input [][]rune, line, col int) ([]rune, string, int) {
	if line < 0 || line >= len(input) || col <= 0 || col > len(input[line]) {
		return nil, "", 0
	}
	current := input[line]
	text := string(current)
	if !strings.ContainsRune(text, '\\') {
		return nil, "", 0
	}
	var throughLine strings.Builder
	for _, preceding := range input[:line] {
		throughLine.WriteString(string(preceding))
		throughLine.WriteByte('\n')
	}
	throughLine.WriteString(text)
	meta := parser.ParseInput(throughLine.String()).Meta
	if meta == "" || strings.ContainsAny(meta, "\r\n") {
		return nil, "", 0
	}
	commandStart := len([]rune(strings.TrimRightFunc(text, unicode.IsSpace))) - len([]rune(meta))
	if col <= commandStart {
		return nil, "", 0
	}
	return current, meta, commandStart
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
