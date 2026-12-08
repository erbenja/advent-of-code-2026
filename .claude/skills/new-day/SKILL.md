---
name: new-day
description: Scaffold a new Advent of Code day folder (solver stub, assignment from the website, example testdata, test file). Use when the user starts a new day/puzzle.
argument-hint: <day number>
---

Scaffold `day$ARGUMENTS/`. If no number is given, use the next one after the highest existing `day*/` folder. Stop if the folder already exists.

1. Create `day<N>/solver.go`:
   ```go
   package main

   import (
   	"bufio"
   	"os"
   )

   func Solve(input *os.File, args []string) int {
   	scanner := bufio.NewScanner(input)
   	for scanner.Scan() {
   		_ = scanner.Text()
   	}
   	return 0
   }
   ```
   Leave the body as a stub. The user writes the logic.

2. Fetch the assignment from the website into `day<N>/assignment.md`:
   ```sh
   python3 -I .claude/skills/new-day/fetch_assignment.py <N> > day<N>/assignment.md
   ```
   This gets only part 1 unless `AOC_SESSION` (the user's session cookie) is set in the environment. Never ask for the cookie or write it to a file. If the user unlocks part 2 later, run the command again to refresh the file.

3. Create the test data in `day<N>/testdata/`:
   - Write each example input from `assignment.md` (the code blocks the puzzle uses as example input) to `example-part<P>-<NN>`, numbered in page order, e.g. `example-part1-01`, `example-part1-02`. Copy it exactly with a trailing newline. Skip blocks that are only illustrations, such as step-by-step walkthroughs of an example that's already saved.
   - If the page has no clear example, create an empty `example-part1-01`.
   - `task`: if `AOC_SESSION` is set in the environment, download it with `curl -sf -A "aoc-assignment-fetcher" -b "session=$AOC_SESSION" https://adventofcode.com/2026/day/<N>/input -o day<N>/testdata/task`. Otherwise create an empty `task` and ask the user to paste their puzzle input into it. The input is unique to each user, so it can't be fetched without their login.

4. Create `day<N>/solver_test.go` as a table test, with one case per example file plus `part1 task`. `args` and `expected` start as `nil`. The user enters the args. **Never fill in a task answer.** Fill in an `example*` case's `expected` only when `assignment.md` states that example's answer outright (e.g. `**`16`**`); copy it exactly, as `ptr(<value>)`. Never derive an answer the page doesn't state.
   ```go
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
   		{name: "example-part1-01", input: "testdata/example-part1-01", args: nil, expected: nil},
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
   ```

5. Run `go build -buildmode=plugin -o plugin/day<N>.so ./day<N>` to confirm it compiles, then report the files you created.
