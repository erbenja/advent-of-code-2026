package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

type WaypointDistanceMap map[string]int
type DistanceMap map[string]WaypointDistanceMap

func buildDistaceMap(pattern string) DistanceMap {
	var distanceMap = DistanceMap{}
	waypoints := strings.Split(pattern, "")

	for index := range len(waypoints) {
		waypoint := waypoints[index]
		var localMap = WaypointDistanceMap{}
		var distance = len(waypoints)
		localMap[waypoint] = distance
		distance--

		// fmt.Println(index, waypoint)

		startIndex := index - 1

		for currentIndex := startIndex; currentIndex != index; currentIndex-- {
			if currentIndex < 0 {
				currentIndex = len(waypoints) - 1
			}

			if currentIndex == index {
				break
			}

			localMap[waypoints[currentIndex]] = distance
			distance--
			// fmt.Print(waypoints[currentIndex])
		}

		distanceMap[waypoint] = localMap

		// fmt.Println()
	}

	return distanceMap
}

func walkProgram(program string, distanceMap DistanceMap, startingWaypoint string) int {
	var distance int = 0
	var lastEndpoint = startingWaypoint
	for _, waypointRune := range program {
		waypoint := string(waypointRune)
		distance = distance + distanceMap[lastEndpoint][waypoint]
		lastEndpoint = waypoint

	}

	return distance
}

func optimizeProgram(program string, pattern string) string {
	var optimzedProgram string = ""
	var reversedPart []string = strings.Split(pattern[1:], "")
	slices.Reverse(reversedPart)
	var patternReordered = []string{string(pattern[0])}
	patternReordered = append(patternReordered, reversedPart...)

	for _, waypoint := range patternReordered {
		expression, _ := regexp.Compile(string(waypoint))
		found := expression.FindAllString(program, -1)
		optimzedProgram = strings.Join([]string{optimzedProgram, strings.Join(found, "")}, "")
	}

	return optimzedProgram
}

func Solve(input *os.File, args []string) int {
	var pathPattern = args[0]
	var startingWaypoint = args[1]
	var useProgramOptimization = args[2] == "1"

	distanceMap := buildDistaceMap(pathPattern)
	// fmt.Println(distanceMap)

	scanner := bufio.NewScanner(input)
	scanner.Scan()
	program := scanner.Text()
	// fmt.Println("program: ", program)

	if useProgramOptimization {
		program = optimizeProgram(program, pathPattern)
		fmt.Println("optimized program: ", program)
	}

	answer := walkProgram(program, distanceMap, startingWaypoint)

	if scanner.Err() != nil {
		fmt.Println("error")
		// Handle error.
	}

	return answer
}
