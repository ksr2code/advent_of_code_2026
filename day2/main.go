package main

import (
	"fmt"
	"os"
	"strings"
)

func findDist(input string) {
	program := strings.TrimSpace(input)
	// program := "vvvvvv"
	waypoints := "roygbv"
	distance := 0
	j := 0

	for i := range program {
		for {
			if j == 5 {
				j = 0
				distance++
			} else {
				j++
				distance++
			}
			if program[i] == waypoints[j] {
				break
			}
		}
	}

	fmt.Println("init distance:", distance)
}

func maxDist(input string) {
	program := strings.TrimSpace(input)
	// program := "roygbvroygbvroygbv"
	waypointsMax := "rvbgyo"
	start := 0
	extracted := ""
	for len(program) > 0 {
		for j := 0; j < len(program); j++ {
			if program[j] == waypointsMax[start] {
				extracted += string(program[j])
				program = program[:j] + program[j+1:]
				j--
			}
		}
		start++
		if start == 6 {
			start = 0
		}
	}
	fmt.Println(extracted)
	findDist(extracted)
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	findDist(string(input))
	maxDist(string(input))
}
