package main

import (
	"os"
	"testing"
)

func ptr(v int) *int { return &v }

func TestSolve(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		args     []string
		expected *int
	}{
		{name: "example-part1-01", input: "testdata/example-part1-01", args: nil, expected: ptr(1)},
		{name: "example-part1-02", input: "testdata/example-part1-02", args: nil, expected: ptr(1)},
		{name: "example-part1-03", input: "testdata/example-part1-03", args: nil, expected: ptr(1)},
		{name: "example-part1-04", input: "testdata/example-part1-04", args: nil, expected: ptr(1)},
		{name: "example-part1-05", input: "testdata/example-part1-05", args: nil, expected: ptr(2)},
		{name: "example-part1-06", input: "testdata/example-part1-06", args: nil, expected: ptr(2)},
		{name: "example-part1-07", input: "testdata/example-part1-07", args: nil, expected: ptr(2)},
		{name: "example-part1-08", input: "testdata/example-part1-08", args: nil, expected: ptr(2)},
		{name: "example-part1-09", input: "testdata/example-part1-09", args: nil, expected: ptr(5)},
		{name: "example-part1-10", input: "testdata/example-part1-10", args: nil, expected: ptr(30)},
		{name: "part1 task", input: "testdata/task", args: nil, expected: nil},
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
