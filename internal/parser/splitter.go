// code copied from https://github.com/jackc/tern/blob/master/migrate/internal/sqlsplit/sqlsplit.go
package parser

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Split splits sql into into a slice of strings each containing one SQL statement.
func SplitSQLStatements(sql string) []string {
	l := scanSQL(sql, false)
	if len(l.statements) == 0 {
		l.statements = []string{sql}
	}

	return l.statements
}

// Input separates SQL from an optional trailing backslash command.
type Input struct {
	SQL, Meta string
	Complete  bool
}

// ParseInput recognizes semicolons and backslash commands outside SQL literals and comments.
func ParseInput(input string) Input {
	input = strings.TrimSpace(input)
	l := scanSQL(input, true)
	if l.metaStart >= 0 {
		return Input{SQL: strings.TrimSpace(input[:l.metaStart]), Meta: input[l.metaStart:], Complete: true}
	}
	return Input{SQL: input, Complete: input == "" || l.terminated}
}

func scanSQL(input string, interactive bool) *sqlLexer {
	l := &sqlLexer{src: input, stateFn: rawState, interactive: interactive, metaStart: -1}
	for l.stateFn != nil {
		l.stateFn = l.stateFn(l)
	}
	return l
}

type sqlLexer struct {
	src     string
	start   int
	pos     int
	nested  int // multiline comment nesting level.
	stateFn stateFn

	interactive bool
	metaStart   int
	terminated  bool
	hasSQL      bool
	statements  []string
}

func (l *sqlLexer) addStatement(s string) {
	s = strings.TrimSpace(s)
	if len(s) > 0 {
		l.statements = append(l.statements, s)
	}
}

type stateFn func(*sqlLexer) stateFn

func rawState(l *sqlLexer) stateFn {
	for {
		r, width := utf8.DecodeRuneInString(l.src[l.pos:])
		l.pos += width

		if width == 0 {
			if l.hasSQL {
				l.addStatement(l.src[l.start:l.pos])
			}
			return nil
		}
		if unicode.IsSpace(r) {
			continue
		}
		next, nextWidth := utf8.DecodeRuneInString(l.src[l.pos:])
		if r == '-' && next == '-' {
			l.pos += nextWidth
			return oneLineCommentState
		}
		if r == '/' && next == '*' {
			l.pos += nextWidth
			return multilineCommentState
		}
		l.terminated = r == ';'
		l.hasSQL = l.hasSQL || !l.terminated

		switch r {
		case ';':
			l.addStatement(l.src[l.start:l.pos])
			l.start = l.pos
			l.hasSQL = false
			return rawState
		case '\\':
			if l.interactive {
				l.metaStart = l.pos - width
				return nil
			}
		}
		if quoted := l.quotedState(r, next, nextWidth); quoted != nil {
			return quoted
		}
	}
}

func (l *sqlLexer) quotedState(r, next rune, nextWidth int) stateFn {
	switch r {
	case 'e', 'E':
		if next == '\'' && l.atTokenStart() {
			l.pos += nextWidth
			return escapeStringState
		}
	case '\'':
		return singleQuoteState
	case '"':
		return doubleQuoteState
	case '$':
		if !l.atTokenStart() {
			return nil
		}
		if tag, ok := readDollarTag(l.src[l.pos:]); ok {
			l.pos += len(tag) + 1
			return dollarQuoteState(tag)
		}
	}
	return nil
}

// Both opening markers start with one ASCII byte. They can also be part of
// an unquoted identifier, in which case they do not open a string.
func (l *sqlLexer) atTokenStart() bool {
	previous, _ := utf8.DecodeLastRuneInString(l.src[:l.pos-1])
	return l.pos == 1 || previous < utf8.RuneSelf &&
		!unicode.IsLetter(previous) && !unicode.IsDigit(previous) && previous != '_' && previous != '$'
}

func singleQuoteState(l *sqlLexer) stateFn {
	for {
		r, width := utf8.DecodeRuneInString(l.src[l.pos:])
		l.pos += width

		switch r {
		case '\'':
			nextRune, width := utf8.DecodeRuneInString(l.src[l.pos:])
			if nextRune != '\'' {
				return rawState
			}
			l.pos += width
		case utf8.RuneError:
			if width != 0 {
				continue
			}
			if l.pos-l.start > 0 {
				l.addStatement(l.src[l.start:l.pos])
				l.start = l.pos
			}
			return nil
		}
	}
}

func doubleQuoteState(l *sqlLexer) stateFn {
	for {
		r, width := utf8.DecodeRuneInString(l.src[l.pos:])
		l.pos += width

		switch r {
		case '"':
			nextRune, width := utf8.DecodeRuneInString(l.src[l.pos:])
			if nextRune != '"' {
				return rawState
			}
			l.pos += width
		case utf8.RuneError:
			if width != 0 {
				continue
			}
			if l.pos-l.start > 0 {
				l.addStatement(l.src[l.start:l.pos])
				l.start = l.pos
			}
			return nil
		}
	}
}

func dollarQuoteState(openingTag string) func(l *sqlLexer) stateFn {
	return func(l *sqlLexer) stateFn {
		for {
			r, width := utf8.DecodeRuneInString(l.src[l.pos:])
			l.pos += width

			switch r {
			case '$':
				tag, ok := readDollarTag(l.src[l.pos:])
				if ok && tag == openingTag {
					l.pos += len(tag) + 1 // tag + "$"
					return rawState
				}
			case utf8.RuneError:
				if width != 0 {
					continue
				}
				if l.pos-l.start > 0 {
					l.addStatement(l.src[l.start:l.pos])
					l.start = l.pos
				}
				return nil
			}
		}
	}
}

func readDollarTag(src string) (tag string, ok bool) {
	nextRune, width := utf8.DecodeRuneInString(src)
	if nextRune == '$' {
		return "", true
	}

	if !unicode.IsLetter(nextRune) && nextRune != '_' {
		// Not a valid identifier. Perhaps it's a positional parameter like $1.
		return "", false
	}

	tagWidth := width
	for {
		nextRune, width := utf8.DecodeRuneInString(src[tagWidth:])
		if nextRune == '$' {
			return src[:tagWidth], true
		} else if unicode.IsLetter(nextRune) || nextRune == '_' || ('0' <= nextRune && nextRune <= '9') {
			tagWidth += width
		} else {
			// Unexpected rune or end of string. This is not a valid identifier, bail out.
			return "", false
		}
	}
}

func escapeStringState(l *sqlLexer) stateFn {
	for {
		r, width := utf8.DecodeRuneInString(l.src[l.pos:])
		l.pos += width

		switch r {
		case '\\':
			_, width = utf8.DecodeRuneInString(l.src[l.pos:])
			l.pos += width
		case '\'':
			nextRune, width := utf8.DecodeRuneInString(l.src[l.pos:])
			if nextRune != '\'' {
				return rawState
			}
			l.pos += width
		case utf8.RuneError:
			if width != 0 {
				continue
			}
			if l.pos-l.start > 0 {
				l.addStatement(l.src[l.start:l.pos])
				l.start = l.pos
			}
			return nil
		}
	}
}

func oneLineCommentState(l *sqlLexer) stateFn {
	for {
		r, width := utf8.DecodeRuneInString(l.src[l.pos:])
		l.pos += width

		switch r {
		case '\n', '\r':
			return rawState
		case utf8.RuneError:
			if width != 0 {
				continue
			}
			if l.hasSQL {
				l.addStatement(l.src[l.start:l.pos])
				l.start = l.pos
			}
			return nil
		}
	}
}

func multilineCommentState(l *sqlLexer) stateFn {
	for {
		r, width := utf8.DecodeRuneInString(l.src[l.pos:])
		l.pos += width

		switch r {
		case '/':
			nextRune, width := utf8.DecodeRuneInString(l.src[l.pos:])
			if nextRune == '*' {
				l.pos += width
				l.nested++
			}
		case '*':
			nextRune, width := utf8.DecodeRuneInString(l.src[l.pos:])
			if nextRune != '/' {
				continue
			}

			l.pos += width
			if l.nested == 0 {
				return rawState
			}
			l.nested--

		case utf8.RuneError:
			if width != 0 {
				continue
			}
			l.terminated = false
			if l.pos-l.start > 0 {
				l.addStatement(l.src[l.start:l.pos])
				l.start = l.pos
			}
			return nil
		}
	}
}
