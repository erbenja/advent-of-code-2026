# Advent of Code 2026 (Go)

## Ground rules
- **Never modify solvers.** `day<N>/solver.go` and any other solving code belong to the user. Claude handles tooling only: scaffolding, building, running, tests and git. The only solver code Claude writes is the empty stub that `/new-day` creates.
- **Never hint, and never show answers the user doesn't already have.** Don't suggest approaches or algorithms, and don't point out logic bugs. Don't work out an answer yourself, by hand, with a script or with any other method. When a run fails, report what happened (the compiler error, or the panic message and its file:line) and nothing more.
- **Never put a puzzle answer into a test.** Task answers are typed in by the user. Until they are, the test must fail with `No answer entered yet`. Don't compute an answer and paste it in, even if a run printed one.
  - **The only exception is example answers that the puzzle text on the website states outright.** Claude may enter one of those for an `example*` case, taken word for word from `assignment.md` or other puzzle text the user has shared. Never derive, compute or guess an example answer.

## Layout
- `runner.go`: loads `plugin/day<N>.so` and calls its `Solve(os.Stdin, os.Args[2:])`, then prints the int result.
- `day<N>/solver.go`: `package main` and must export `func Solve(input *os.File, args []string) int`. Puzzle parameters (pattern, mode flags, counts…) come in through `args`, not hard-coded values.
- `day<N>/assignment.md`: the puzzle text from the website, fetched with `.claude/skills/new-day/fetch_assignment.py <N>`. Part 2 needs `AOC_SESSION` set. Example answers stated here may go into tests.
- `day<N>/testdata/`: inputs copied from the puzzle website. Name examples `example-part<P>-<NN>` (part number, two-digit index), e.g. `example-part1-01`, `example-part2-03`. The real puzzle input is always `task`. Test case names match the file name (`part<P> task` for task cases).
- `plugin/*.so`: build output, gitignored.

## Commands
```sh
go build -buildmode=plugin -o plugin/day<N>.so ./day<N>   # build one day
go run runner.go <N> [args...] < day<N>/testdata/task     # run
go test ./day<N>/                                         # test one day
```
Rebuild the plugin after every change to `day<N>/`, because the runner loads the `.so`, not the source.

## Tests
One `day<N>/solver_test.go` per day. Each case states its input (a `testdata/` file) and `args` directly, plus its `expected` value. For task cases the user enters it. For example cases it is the answer the website states:

```go
{name: "example-part1-01", input: "testdata/example-part1-01", args: []string{"<arg1>", "<arg2>"}, expected: ptr(<website value>)}, // stated on the website
{name: "part1 task", input: "testdata/task", args: []string{"<arg1>", "<arg2>"}, expected: nil}, // nil = not entered yet
```
When `args` is nil the case fails with `No args entered yet`; use `[]string{}` for a puzzle that takes no args. When `expected` is nil it fails with `No answer entered yet`. The user enters args, because Claude doesn't guess puzzle parameters.
