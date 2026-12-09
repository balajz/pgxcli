package parser_test

import (
	"testing"

	"github.com/balajz/pgxcli/internal/parser"
	"github.com/stretchr/testify/assert"
)

func TestSplitSQLStatements(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{"Empty", "", []string{""}},
		{"WhitespaceOnly", "   \n\t  ", []string{"   \n\t  "}},
		{"SingleStatement", "SELECT 1;", []string{"SELECT 1;"}},
		{"NoTrailingSemicolon", "SELECT 1", []string{"SELECT 1"}},
		{"MultipleStatements", "SELECT 1; SELECT 2; SELECT 3;", []string{"SELECT 1;", "SELECT 2;", "SELECT 3;"}},
		{"LeadingAndTrailingSemicolons", ";SELECT 1;;", []string{";", "SELECT 1;", ";"}},
		{"EmptyStatementsBetweenValids", "SELECT 1;;SELECT 2;", []string{"SELECT 1;", ";", "SELECT 2;"}},
		{"MultilineStatements", "SELECT\n1;\nSELECT\n2;", []string{"SELECT\n1;", "SELECT\n2;"}},
		{"SemicolonInStringLiteral", "SELECT 'value;with;semicolons';", []string{"SELECT 'value;with;semicolons';"}},
		{"SemicolonInDoubleQuotedIdentifier", `SELECT "col;name" FROM t;`, []string{`SELECT "col;name" FROM t;`}},
		{"DoubleSingleQuoteEscaping", "SELECT 'it''s;fine';", []string{"SELECT 'it''s;fine';"}},
		{"MultilineComment", "SELECT 1; /* comment; inside */ SELECT 2;", []string{"SELECT 1;", "/* comment; inside */ SELECT 2;"}},
		{"NestedCommentLikeInput", "SELECT 1 /* outer /* inner */ still */; SELECT 2;", []string{"SELECT 1 /* outer /* inner */ still */;", "SELECT 2;"}},
		{"LineCommentAtEndNoSemicolon", "SELECT 1 -- comment", []string{"SELECT 1 -- comment"}},
		{"MixedCommentStyles", "SELECT 1; -- c1\n/* c2; */ SELECT 2;", []string{"SELECT 1;", "-- c1\n/* c2; */ SELECT 2;"}},
		{"SemicolonInDollarQuotedString", "SELECT $$abc;def$$;", []string{"SELECT $$abc;def$$;"}},
		{"Unicode", "SELECT '你好;世界';", []string{"SELECT '你好;世界';"}},
		{"UnclosedString", "SELECT 'abc;", []string{"SELECT 'abc;"}},
		{"UnclosedComment", "SELECT 1; /* unclosed", []string{"SELECT 1;", "/* unclosed"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.SplitSQLStatements(tt.sql)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseInput(t *testing.T) {
	for _, tc := range []struct {
		input, meta string
		complete    bool
	}{
		{"SELECT 1\n\\g", "\\g", true},
		{"SELECT 1 \\p", "\\p", true},
		{"\\cd 'C:\\Users'", "\\cd 'C:\\Users'", true},
		{"SELECT 'unfinished;", "", false},
		{"SELECT 1; -- trailing comment", "", true},
		{"SELECT 1; /* unfinished", "", false},
		{"SELECT 1 -- comment \\g", "", false},
		{"SELECT 1 -- comment \\\n\\g", "\\g", true},
		{"SELECT 'a\\g';", "", true},
		{"SELECT $tag$x$\\g\n\\p$tag$;", "", true},
		{"SELECT $tag$x$\\g\n\\p", "", false},
		{"SELECT '�';", "", true},
		{"SELECT column$tag$ FROM t;", "", true},
	} {
		got := parser.ParseInput(tc.input)
		assert.Equal(t, tc.complete, got.Complete, tc.input)
		assert.Equal(t, tc.meta, got.Meta, tc.input)
	}
	assert.Equal(t, []string{"SELECT 1;"}, parser.SplitSQLStatements("SELECT 1; -- trailing comment"))
}
