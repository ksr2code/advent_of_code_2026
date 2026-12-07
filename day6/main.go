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

func candidatesByNode(nodes map[int][]int, c1, c2, c3 Coord) map[int][]Coord {
	d1 := bfsFrom(1, nodes)
	d2 := bfsFrom(2, nodes)
	d3 := bfsFrom(3, nodes)

	bySig := make(map[[3]int][]int)
	maxDist := 0
	for id := range nodes {
		sig := [3]int{d1[id], d2[id], d3[id]}
		bySig[sig] = append(bySig[sig], id)
		if d1[id] > maxDist {
			maxDist = d1[id]
		}
	}

	candidates := make(map[int][]Coord)
	for x := c1.X - maxDist; x <= c1.X+maxDist; x++ {
		for y := c1.Y - maxDist; y <= c1.Y+maxDist; y++ {
			sig := [3]int{
				abs(x-c1.X) + abs(y-c1.Y),
				abs(x-c2.X) + abs(y-c2.Y),
				abs(x-c3.X) + abs(y-c3.Y),
			}
			for _, id := range bySig[sig] {
				candidates[id] = append(candidates[id], Coord{x, y})
			}
		}
	}
	return candidates
}

func assignCoords(nodes map[int][]int, c1, c2, c3 Coord) map[int]Coord {
	candidates := candidatesByNode(nodes, c1, c2, c3)
	coords := make(map[int]Coord)
	owner := make(map[Coord]int)

	place := func(id int, c Coord) {
		coords[id] = c
		owner[c] = id
		delete(candidates, id)
	}

	for progress := true; progress && len(coords) < len(nodes); {
		progress = false
		for id, cands := range candidates {
			keep := cands[:0]
			for _, cell := range cands {
				if _, taken := owner[cell]; !taken && isValid(id, cell, nodes, coords) {
					keep = append(keep, cell)
				}
			}
			candidates[id] = keep
			if len(keep) == 1 {
				place(id, keep[0])
				progress = true
			}
		}
	}

	if len(coords) < len(nodes) {
		panic(
			fmt.Sprintf(
				"assignCoords: stuck with %d of %d nodes placed",
				len(coords),
				len(nodes),
			),
		)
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
