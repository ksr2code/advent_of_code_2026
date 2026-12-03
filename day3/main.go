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

func findRotSquares(rawSlices []string) {
	type Point [2]int
	hashMap := make(map[Point]bool)
	squares := 0

	for i := range rawSlices {
		for j, char := range rawSlices[i] {
			if char == '#' {
				hashMap[Point{i, j}] = true
			}
		}
	}

	for p1 := range hashMap {
		for p2 := range hashMap {
			if p1 == p2 {
				continue
			}
			dr := p2[0] - p1[0]
			dc := p2[1] - p1[1]
			if dr < 0 || dc <= 0 {
				continue
			}

			p3 := Point{p1[0] + dc, p1[1] - dr}
			p4 := Point{p2[0] + dc, p2[1] - dr}

			if hashMap[p3] && hashMap[p4] {
				// fmt.Println(p1, p2, p3, p4)
				squares++
			}
		}
	}

	// squares /= 4
	fmt.Println(squares)
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	rawSlices := strings.Fields(string(input))

	findSquares(rawSlices)
	findRotSquares(rawSlices)
}
