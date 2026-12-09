package commands

// Action is an operation the terminal performs after a command runs.
type Action int

const (
	Continue Action = iota
	Quit
	Clear
)

// Result contains terminal-independent output in display order and an optional action.
type Result struct {
	Sections []Section
	Action   Action
	Query    *QueryRequest
}

// Section contains text or a table with an optional title and footer.
type Section struct {
	Title  string
	Text   string
	Table  *Table
	Footer string
}

// Table holds column labels and cell values for a command's result.
type Table struct {
	Columns []string
	Rows    [][]any
}
