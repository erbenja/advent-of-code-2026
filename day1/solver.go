package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func compare(a int, b int, order string) bool {
	if order == "min" {
		return a < b
	}
	return a > b
}

func Solve(input *os.File, args []string) int {
	var order = args[0]
	var itemCount, err = strconv.Atoi(args[1])
	if err != nil {
		panic("Item count is not integer")
	}

	var m = map[string]int{}
	var countArr []int
	var candidates []string

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		key := scanner.Text()

		_, ok := m[key]
		if !ok {
			m[key] = 0
		}
		m[key]++
	}

	var initCount int = itemCount
	for key, value := range m {
		fmt.Println(key, ":", value)

		if initCount > 0 {
			candidates = append(candidates, key)
			initCount--

			if initCount == 0 {
				sort.Slice(candidates, func(i, j int) bool {
					return compare(m[candidates[i]], m[candidates[j]], order)
				})
			}

			fmt.Println(candidates)

			continue
		}

		if compare(m[key], m[candidates[2]], order) {
			candidates[2] = key

			sort.Slice(candidates, func(i, j int) bool {
				return compare(m[candidates[i]], m[candidates[j]], order)
			})
		}

		fmt.Println(candidates)
	}

	var answer int = 1
	for index := range candidates {
		value, _ := strconv.Atoi(candidates[index])
		// if (!err) {
		answer = answer * value
		// }
	}

	fmt.Printf("Top key %s with count %d\n", candidates, countArr)

	if scanner.Err() != nil {
		fmt.Println("error")
		// Handle error.
	}

	return answer
}
