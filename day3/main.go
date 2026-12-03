package main

import (
	"fmt"
	"os"
	"strings"
)

func findSquares(rawSlices []string) {
	fmt.Println(len(rawSlices), len(rawSlices[0]))
	squares := 0

	for i := 0; i < len(rawSlices); i++ {
		var hashCols []int
		for j := 0; j < len(rawSlices[i]); j++ {
			if rawSlices[i][j] == '#' {
				hashCols = append(hashCols, j)
			}
		}
		for a := 0; a < len(hashCols); a++ {
			for b := a + 1; b < len(hashCols); b++ {
				c1 := hashCols[a]
				c2 := hashCols[b]
				sideLength := c2 - c1
				if i+sideLength < len(rawSlices) && rawSlices[i+sideLength][c1] == '#' &&
					rawSlices[i+sideLength][c2] == '#' {
					squares++
				}
			}
		}
	}
	fmt.Println(squares)
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	rawSlices := strings.Fields(string(input))

	findSquares(rawSlices)
}
