package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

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

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	rawStrings := strings.Fields(string(input))
	fmt.Println(findMid(rawStrings))
}
