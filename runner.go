package main

import (
	"fmt"
	"os"
	"plugin"
	"strings"
)

func main() {
	var day = os.Args[1]
	path := []string{"plugin/day", day, ".so"}

	solver, err := plugin.Open(strings.Join(path, ""))
	if err != nil {
		panic(err)
	}

	solve, err := solver.Lookup("Solve")
	if err != nil {
		panic(err)
	}

	solveTask, ok := solve.(func(*os.File, []string) int)

	if !ok {
		panic("Unexpected error from plugin module symbol")
	}

	fmt.Println(solveTask(os.Stdin, os.Args[2:]))
}
