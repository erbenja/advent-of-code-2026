package main

import (
	"os"
	"testing"
)

func ptr(v int) *int { return &v }

// args: nil = not entered yet. Use []string{} for a puzzle that takes no args.
// expected: nil = not entered yet. Only you enter task answers.
func TestSolve(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		args     []string
		expected *int
	}{
		{name: "example-part1-01", input: "testdata/example-part1-01", args: []string{"max", "3"}, expected: ptr(186276)},
		{name: "part1 task", input: "testdata/task", args: []string{"max", "3"}, expected: ptr(208811148)},
		{name: "example-part2-01", input: "testdata/example-part2-01", args: []string{"min", "3"}, expected: ptr(193050)},
		{name: "part2 task", input: "testdata/task", args: []string{"min", "3"}, expected: ptr(36672000)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.args == nil {
				t.Fatal("No args entered yet")
			}
			if tc.expected == nil {
				t.Fatal("No answer entered yet")
			}
			f, err := os.Open(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if got := Solve(f, tc.args); got != *tc.expected {
				t.Errorf("Solve(%v) = %d; want %d", tc.args, got, *tc.expected)
			}
		})
	}
}
