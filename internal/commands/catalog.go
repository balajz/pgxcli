// Package commands describes and resolves pgxcli's backslash commands.
package commands

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// Invocation is the parsed input to a command.
type Invocation struct {
	Arguments string
	Verbose   bool
}

type Definition struct {
	Name, Usage, Description string
	Aliases                  []string
	FoldCase                 bool
	AllowPlus                bool
	ShowTiming               bool
	CompleteArguments        func(prefix string, limit int) (words, descriptions []string)
	// Run is nil for commands dispatched through the legacy PGX Special adapter.
	Run func(context.Context, Invocation) (Result, error)
}

type Catalog struct {
	definitions []Definition
	exact       map[string]int
	folded      map[string]int
	names       []string
}

func New(definitions []Definition) (*Catalog, error) {
	c := &Catalog{
		definitions: slices.Clone(definitions),
		exact:       make(map[string]int),
		folded:      make(map[string]int),
	}
	for i := range c.definitions {
		def := &c.definitions[i]
		def.Aliases = slices.Clone(def.Aliases)
		for _, name := range append([]string{def.Name}, def.Aliases...) {
			if err := c.add(name, i, def.FoldCase); err != nil {
				return nil, err
			}
		}
	}
	sort.Strings(c.names)
	return c, nil
}

func (c *Catalog) add(name string, index int, foldCase bool) error {
	if !strings.HasPrefix(name, "\\") || len(name) == 1 ||
		strings.ContainsFunc(name, unicode.IsSpace) || strings.HasSuffix(name, "+") {
		return fmt.Errorf("invalid command name %q", name)
	}
	lower := strings.ToLower(name)
	_, exact := c.exact[name]
	_, folded := c.folded[lower]
	if exact || folded {
		return fmt.Errorf("duplicate command name or alias %q", name)
	}
	if foldCase {
		for existing := range c.exact {
			if strings.ToLower(existing) == lower {
				return fmt.Errorf("duplicate command name or alias %q", name)
			}
		}
		c.folded[lower] = index
	}
	c.exact[name] = index
	c.names = append(c.names, name)
	return nil
}

func (c *Catalog) Lookup(name string) (Definition, bool) {
	index, ok := c.exact[name]
	if !ok {
		index, ok = c.folded[strings.ToLower(name)]
	}
	if !ok {
		return Definition{}, false
	}
	def := c.definitions[index]
	def.Aliases = slices.Clone(def.Aliases)
	return def, true
}

func (c *Catalog) Complete(prefix string, limit int) (names, descriptions []string) {
	for _, name := range c.names {
		if len(names) >= limit {
			break
		}
		def, _ := c.Lookup(name)
		candidate := name
		if strings.HasSuffix(prefix, "+") && def.AllowPlus {
			candidate += "+"
		}
		match := strings.HasPrefix(candidate, prefix)
		if def.FoldCase {
			match = strings.HasPrefix(strings.ToLower(candidate), strings.ToLower(prefix))
		}
		if match {
			names = append(names, candidate)
			descriptions = append(descriptions, def.Description)
		}
	}
	return names, descriptions
}

func (c *Catalog) Help() string {
	var out strings.Builder
	out.WriteString("Backslash commands\n")
	for _, name := range c.names {
		def, _ := c.Lookup(name)
		if name != def.Name {
			continue
		}
		fmt.Fprintf(&out, "  %s — %s", def.Usage, def.Description)
		if len(def.Aliases) > 0 {
			fmt.Fprintf(&out, " (aliases: %s)", strings.Join(def.Aliases, ", "))
		}
		out.WriteByte('\n')
	}
	return strings.TrimSuffix(out.String(), "\n")
}

// Split separates a command token from its argument text.
func Split(input string) (name, arguments string) {
	if separator := strings.IndexFunc(input, unicode.IsSpace); separator >= 0 {
		return input[:separator], strings.TrimSpace(input[separator:])
	}
	return input, ""
}
