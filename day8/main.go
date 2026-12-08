package main

import "fmt"

func extendSeed(seed string, length int) string {
	for i := 0; len(seed) < length; i++ {
		for j := i + i; j >= i; j-- {
			seed += string(seed[j])
		}
	}
	// fmt.Println(seed)
	return seed
}

// block(i) = i(i + 1) / 2
// offset = pos - block(i)Start
// sourcePos = 2i - offset

func searchPass(seed string, start int, length int) string {
	result := ""
	lenSeed := len(seed)

	for len(result) < length {
		pos := start - 1 + len(result)
		for pos >= lenSeed {
			blockStart := lenSeed
			next := lenSeed
			blockCount := 0
			for i := 1; next <= pos; i++ {
				blockStart = next
				next = lenSeed + i*(i+1)/2
				blockCount = i - 1
			}
			offset := pos - blockStart
			pos = 2*blockCount - offset
		}
		result += string(seed[pos])
	}
	return result
}

func main() {
	// seed := "abcde"
	// start := 1000000
	// length := 8
	seed := "grbnkwpq"
	start := 100000000001349
	length := 16
	// newSeed := extendSeed(seed, start+length)
	// password1 := newSeed[start-1 : start+length-1]
	// fmt.Println(password1)
	password := searchPass(seed, start, length)
	fmt.Println(password)
}
