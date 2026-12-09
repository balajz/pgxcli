package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// QueryBuffer stores SQL submitted with a meta-command and the last statement sent.
type QueryBuffer struct {
	Pending  string
	Previous string
}

func (b *QueryBuffer) currentOrPrevious() string {
	if b.Pending != "" {
		return b.Pending
	}
	return b.Previous
}

// QueryRequest asks the session to execute SQL once or repeatedly.
type QueryRequest struct {
	SQL      string
	Interval time.Duration
	Count    int
}

// QueryBufferDefinitions registers commands that inspect, clear, or send buffered SQL.
func QueryBufferDefinitions(buffer *QueryBuffer) []Definition {
	return []Definition{
		{
			Name: "\\p", Usage: "\\p", Description: "Print the pending or previous query.", Aliases: []string{"\\print"},
			Run: withoutArguments(func() Result {
				query := buffer.currentOrPrevious()
				if query == "" {
					query = "Query buffer is empty."
				}
				return Result{Sections: []Section{{Text: query}}}
			}),
		},
		{
			Name: "\\r", Usage: "\\r", Description: "Clear the pending query.", Aliases: []string{"\\reset"},
			Run: withoutArguments(func() Result {
				buffer.Pending = ""
				return Result{}
			}),
		},
		{
			Name: "\\g", Usage: "\\g", Description: "Execute the pending or previous query.",
			Run: withoutArguments(func() Result {
				return buffer.send(QueryRequest{})
			}),
		},
		{
			Name: "\\watch", Usage: "\\watch [seconds] [count=N]",
			Description: "Repeat the pending or previous query until interrupted.",
			Run: func(_ context.Context, input Invocation) (Result, error) {
				request, err := parseWatch(input.Arguments)
				if err != nil {
					return Result{}, err
				}
				return buffer.send(request), nil
			},
		},
	}
}

func withoutArguments(run func() Result) func(context.Context, Invocation) (Result, error) {
	return func(_ context.Context, input Invocation) (Result, error) {
		if input.Arguments != "" {
			return Result{}, fmt.Errorf("this command takes no arguments")
		}
		return run(), nil
	}
}

func (b *QueryBuffer) send(request QueryRequest) Result {
	request.SQL = b.currentOrPrevious()
	if request.SQL == "" {
		return Result{Sections: []Section{{Text: "Query buffer is empty."}}}
	}
	b.Pending = ""
	return Result{Query: &request}
}

func parseWatch(args string) (QueryRequest, error) {
	request := QueryRequest{Interval: 2 * time.Second}
	var intervalSet, countSet bool
	for _, arg := range strings.Fields(args) {
		key, value, option := strings.Cut(arg, "=")
		switch {
		case option && (key == "count" || key == "c"):
			count, err := strconv.Atoi(value)
			if err != nil || count < 1 || countSet {
				return QueryRequest{}, fmt.Errorf("count must be a single positive integer")
			}
			request.Count, countSet = count, true
		case !option || key == "interval" || key == "i":
			if !option {
				value = key
			}
			interval, err := watchInterval(value)
			if err != nil {
				return QueryRequest{}, err
			}
			if intervalSet {
				return QueryRequest{}, fmt.Errorf("interval can only be specified once")
			}
			request.Interval, intervalSet = interval, true
		default:
			return QueryRequest{}, fmt.Errorf("unknown watch option %q", key)
		}
	}
	return request, nil
}

// watchInterval validates seconds before converting to a duration.
func watchInterval(value string) (time.Duration, error) {
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || !(seconds >= 0.001 && seconds < float64(1<<63-1)/float64(time.Second)) {
		return 0, fmt.Errorf("interval must be a number of seconds, at least 0.001")
	}
	return time.Duration(seconds * float64(time.Second)), nil
}
