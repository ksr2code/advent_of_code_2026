package main

import "fmt"

func extendSeed(seed string, length int) string {
	for i := 0; len(seed) < length; i++ {
		for j := i + i; j >= i; j-- {
			seed += string(seed[j])
		}
	}
	return seed
}

func main() {
	// seed := "abcde"
	// start := 60
	// length := 8
	seed := "grbnkwpq"
	start := 1349
	length := 16
	newSeed := extendSeed(seed, start+length)
	password := newSeed[start-1 : start+length-1]
	fmt.Println(password)
}
