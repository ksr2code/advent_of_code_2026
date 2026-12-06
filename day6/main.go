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

func impNodes(rawStrings []string) map[int][]int {
	nodes := make(map[int][]int)
	for _, s := range rawStrings {
		idStr, connStr, _ := strings.Cut(s, "-")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			panic(err)
		}
		for _, c := range strings.Split(connStr, ",") {
			k, err := strconv.Atoi(c)
			if err != nil {
				panic(err)
			}
			nodes[id] = append(nodes[id], k)
			nodes[k] = append(nodes[k], id)
		}
	}
	return nodes
}

func findMid(rawStr []string) int {
	nodes := impNodes(rawStr)
	dist := make(map[int]int)
	queue := []int{}
	var last int

	for nodeId := range nodes {
		if len(nodes[nodeId]) < 4 {
			queue = append(queue, nodeId)
			dist[nodeId] = 0
		}
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range nodes[curr] {
			if _, visited := dist[next]; !visited {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
				last = next
			}
		}
	}

	// fmt.Println(dist)
	return last
}

func bfsFrom(start int, nodes map[int][]int) map[int]int {
	dist := make(map[int]int)
	queue := []int{}

	dist[start] = 0
	queue = append(queue, start)

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range nodes[curr] {
			if _, visited := dist[next]; !visited {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func isValid(
	id int,
	cand Coord,
	nodes map[int][]int,
	coords map[int]Coord,
) bool {
	for _, neighborID := range nodes[id] {
		if nCoord, placed := coords[neighborID]; placed {
			dist := abs(cand.X-nCoord.X) + abs(cand.Y-nCoord.Y)
			if dist != 1 {
				return false
			}
		}
	}
	return true
}

func assignCoords(nodes map[int][]int, c1, c2, c3 Coord) map[int]Coord {
	bySig := make(map[[3]int][]int)
	candidates := make(map[[3]int][]Coord)
	coords := make(map[int]Coord)

	d1 := bfsFrom(1, nodes)
	d2 := bfsFrom(2, nodes)
	d3 := bfsFrom(3, nodes)
	for id := range nodes {
		sig := [3]int{d1[id], d2[id], d3[id]}
		bySig[sig] = append(bySig[sig], id)
	}

	maxDist := 0
	for _, dist := range d1 {
		if dist > maxDist {
			maxDist = dist
		}
	}

	for x := c1.X - maxDist; x <= c1.X+maxDist; x++ {
		for y := c1.Y - maxDist; y <= c1.Y+maxDist; y++ {
			m1 := abs(x-c1.X) + abs(y-c1.Y)
			m2 := abs(x-c2.X) + abs(y-c2.Y)
			m3 := abs(x-c3.X) + abs(y-c3.Y)

			sig := [3]int{m1, m2, m3}
			if _, ok := bySig[sig]; ok {
				candidates[sig] = append(candidates[sig], Coord{x, y})
			}
		}
	}

	for sig, ids := range bySig {
		if len(ids) == 1 {
			coords[ids[0]] = candidates[sig][0]
		}
	}

	for len(coords) < len(nodes) {
		for sig, ids := range bySig {
			if len(ids) < 2 {
				continue
			}
			if _, alreadyPlaced := coords[ids[0]]; alreadyPlaced {
				continue
			}

			cands := candidates[sig]

			fit0 := isValid(ids[0], cands[0], nodes, coords)
			fit1 := isValid(ids[0], cands[1], nodes, coords)

			if fit0 && !fit1 {
				coords[ids[0]] = cands[0]
				coords[ids[1]] = cands[1]
			} else if fit1 && !fit0 {
				coords[ids[0]] = cands[1]
				coords[ids[1]] = cands[0]
			}
		}
	}

	return coords
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	rawStrings := strings.Fields(string(input))
	fmt.Println(findMid(rawStrings))

	nodes := impNodes(rawStrings)
	// fmt.Println(nodes)
	// coords := assignCoords(nodes, Coord{11, 20}, Coord{10, 22}, Coord{12, 20})
	// fmt.Println(coords[7])
	coords := assignCoords(nodes, Coord{47, 30}, Coord{29, 59}, Coord{56, 35})
	fmt.Println(coords[2026])
}
