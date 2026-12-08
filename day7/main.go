package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Coord struct {
	X, Y int
}

func findCoord(target string, rawStrings []string) (Coord, bool) {
	hasDigit := func(r rune) bool {
		return r >= '0' && r <= '9'
	}

	hasUpper := func(r rune) bool {
		return r >= 'A' && r <= 'Z'
	}

	for _, line := range rawStrings {
		if strings.Contains(line, "is at") {
			var coord Coord
			var name string
			fileds := strings.Fields(line)
			for _, f := range fileds {
				if strings.ContainsFunc(f, hasDigit) {
					x, y, _ := strings.Cut(f, ",")
					coord.X, _ = strconv.Atoi(x)
					coord.Y, _ = strconv.Atoi(y)
				} else if strings.ContainsFunc(f, hasUpper) {
					name = f
				}
			}
			if name == target {
				return coord, true
			}
		} else if strings.Contains(line, "from") {
			var coord1 Coord
			name1 := ""
			name2 := ""
			fileds := strings.Fields(line)
			for _, f := range fileds {
				if strings.ContainsFunc(f, hasDigit) {
					x, y, _ := strings.Cut(f, ",")
					coord1.X, _ = strconv.Atoi(x)
					coord1.Y, _ = strconv.Atoi(y)
				} else if strings.ContainsFunc(f, hasUpper) {
					if name1 == "" {
						name1 = f
					} else {
						name2 = f
					}
				}
			}
			if name1 == target {
				coord2, ok := findCoord(name2, rawStrings)
				if !ok {
					continue
				}
				return Coord{coord1.X + coord2.X, coord1.Y + coord2.Y}, true
			}
		} else if strings.Contains(line, "between") {
			name1 := ""
			name2 := ""
			name3 := ""
			fileds := strings.Fields(line)
			for _, f := range fileds {
				if strings.ContainsFunc(f, hasUpper) {
					if name1 == "" {
						name1 = f
					} else if name2 == "" {
						name2 = f
					} else {
						name3 = f
					}
				}
			}
			if name1 == target {
				coord2, ok := findCoord(name2, rawStrings)
				if !ok {
					continue
				}
				coord3, ok := findCoord(name3, rawStrings)
				if !ok {
					continue
				}
				return Coord{(coord2.X + coord3.X) / 2, (coord2.Y + coord3.Y) / 2}, true
			}
		}
	}

	return Coord{}, false
}

func main() {
	var target string

	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	input = []byte(strings.TrimSuffix(string(input), "\n"))
	rawStrings := strings.Split(string(input), "\n")

	fmt.Println("Enter search target:")
	if _, err := fmt.Scanln(&target); err != nil {
		panic(err)
	}

	coord, ok := findCoord(target, rawStrings)
	if !ok {
		fmt.Println("not found!")
	}
	fmt.Println(coord)
}
