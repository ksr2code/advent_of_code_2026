package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	counts := make(map[int]int)
	for _, s := range strings.Fields(string(input)) {
		n, _ := strconv.Atoi(s)
		counts[n]++
	}

	keys := make([]int, 0, len(counts))
	for num := range counts {
		keys = append(keys, num)
	}

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})

	n := len(keys)
	min1, min2, min3 := keys[0], keys[1], keys[2]
	max1, max2, max3 := keys[n-1], keys[n-2], keys[n-3]

	fmt.Println("min three inputs:", min1, min2, min3)
	fmt.Println(min1 * min2 * min3)

	fmt.Println("max three inputs:", max1, max2, max3)
	fmt.Println(max1 * max2 * max3)
}
