package main

import (
	"fmt"
	"os"
	"strings"
)

// rgbrgbrgbr
// ?rv
// o??v???y
// ??bg?v??
// ??b?????
// ???

func fewInst(rawSlices []string) int {
	totalLength := 0

	for _, code := range rawSlices {
		pattern := []byte{}
		j := 0
		for i := 0; i < len(code); i++ {
			if len(pattern) == 0 {
				pattern = append(pattern, code[0])
				j = 0
			} else if code[i] == '?' {
				if j == len(pattern)-1 {
					j = 0
				} else {
					j++
				}
			} else if pattern[j] == '?' {
				pattern[j] = code[i]
				if j == len(pattern)-1 {
					j = 0
				} else {
					j++
				}
			} else if code[i] != pattern[j] {
				pattern = []byte(code[0 : len(pattern)+1])
				j = 0
				i = -1
			} else {
				if j == len(pattern)-1 {
					j = 0
				} else {
					j++
				}
			}
		}
		totalLength += len(pattern)
		// fmt.Println(string(pattern))
	}
	return totalLength
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	rawSlices := strings.Fields(string(input))
	oneLine := strings.Join(rawSlices, "")
	// fmt.Println(oneLine)

	fmt.Println(fewInst(rawSlices))
	fmt.Println(fewInst([]string{oneLine}))
}
