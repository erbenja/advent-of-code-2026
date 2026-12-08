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
