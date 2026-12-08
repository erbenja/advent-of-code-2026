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
		{name: "example-part1-01", input: "testdata/example-part1-01", args: []string{"roygbv", "r", "0"}, expected: ptr(16)},
		{name: "example-part1-02", input: "testdata/example-part1-02", args: []string{"roygbv", "r", "0"}, expected: ptr(11)},
		{name: "example-part1-03", input: "testdata/example-part1-03", args: []string{"roygbv", "r", "0"}, expected: ptr(30)},
		{name: "example-part1-04", input: "testdata/example-part1-04", args: []string{"roygbv", "r", "0"}, expected: ptr(35)},
		{name: "part1 task", input: "testdata/task", args: []string{"roygbv", "r", "0"}, expected: ptr(3969)},
		{name: "example-part2-01", input: "testdata/example-part2-01", args: []string{"roygbv", "r", "1"}, expected: ptr(32)},
		{name: "example-part2-02", input: "testdata/example-part2-02", args: []string{"roygbv", "r", "1"}, expected: ptr(33)},
		{name: "example-part2-03", input: "testdata/example-part2-03", args: []string{"roygbv", "r", "1"}, expected: ptr(55)},
		{name: "example-part2-04", input: "testdata/example-part2-04", args: []string{"roygbv", "r", "1"}, expected: ptr(103)},
		{name: "part2 task", input: "testdata/task", args: []string{"roygbv", "r", "1"}, expected: ptr(6463)},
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
