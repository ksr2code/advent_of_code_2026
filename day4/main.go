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

func fewInst(rawSlices []string) string {
	for _, code := range rawSlices {
		fmt.Println(code)
		pattern := ""
		j := 0
		for i := 0; i < len(code); i++ {
			if len(pattern) == 0 || code[i] != pattern[j] {
				pattern = code[0:i+1]
				j = 0
			} else if j == len(pattern)-1 {
				j = 0
			} else {
				j++
			}
		}
		fmt.Println(pattern)
	}
	return "end"
}

func main() {
	input, err := os.ReadFile("input2.txt")
	if err != nil {
		panic(err)
	}
	rawSlices := strings.Fields(string(input))

	fmt.Println(fewInst(rawSlices))
}
