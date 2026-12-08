---
name: run-day
description: Build a day's plugin and run it through runner.go on an input file. Use when the user wants to run/try a day's solver.
argument-hint: <day> [input-name] [args...]
---

Arguments: `$ARGUMENTS` = `<day> [input] [args...]`
- `input` is a file name in `day<N>/testdata/`, e.g. `example-part1-01`, `example-part2-03` or `task`. The default is `example-part1-01`.
- `args` are passed to `Solve` as-is. If they are missing, take them from the matching case in `day<N>/solver_test.go`. If they're nil there too, ask the user for the values. Don't guess them.

Steps:
1. `go build -buildmode=plugin -o plugin/day<N>.so ./day<N>`. If it fails, show the compiler error and stop.
2. `go run runner.go <N> <args...> < <input file>`
3. Report the solver's printed output as-is. If it panics, show the panic message and location (file:line) only. Never modify the solver, and don't hint at causes or fixes.
4. Never copy the printed result into a test as the expected answer. Expected values come only from the user, or for examples, from the answer the website states.
