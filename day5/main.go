package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func doOp(num string, s string) string {
	result := "init"

	if s == "oct" {
		n, err := strconv.Atoi(num)
		if err != nil {
			panic(err)
		}
		result = strconv.FormatInt(int64(n), 8)
	} else if s == "bksp" {
		l := len(num)
		if l == 1 {
			return "0"
		}
		result = num[0 : l-1]
	} else if strings.HasPrefix(s, "*") {
		n1, err := strconv.Atoi(num)
		if err != nil {
			panic(err)
		}
		n2, err := strconv.Atoi(s[1:])
		if err != nil {
			panic(err)
		}
		result = strconv.Itoa(n1 * n2)
	} else if strings.HasPrefix(s, "/") {
		n1, err := strconv.Atoi(num)
		if err != nil {
			panic(err)
		}
		n2, err := strconv.Atoi(s[1:])
		if err != nil {
			panic(err)
		}
		result = strconv.Itoa(n1 / n2)
	} else if strings.Contains(s, "->") {
		before, after, found := strings.Cut(s, "->")
		if found {
			result = strings.ReplaceAll(
				num,
				strings.TrimSpace(before),
				strings.TrimSpace(after),
			)
		}
	} else {
		if num == "0" {
			result = s
		} else {
			result = num + s
		}
	}
	return result
}

func combOfThree(buttons []string) int {
	result := 0
	opResults := make([]string, 0)
	for _, b1 := range buttons {
		for _, b2 := range buttons {
			for _, b3 := range buttons {
				result := doOp(doOp(doOp("0", b1), b2), b3)
				opResults = append(opResults, result)
			}
		}
	}
	uniqueResults := make(map[string]struct{})
	for _, res := range opResults {
		uniqueResults[res] = struct{}{}
	}
	for k := range uniqueResults {
		num, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}
		result += num
	}
	// fmt.Println(uniqueResults)
	return result
}

func limitedDigit(buttons []string, limit int) int {
	result := 0
	uniqueResults := make(map[string]struct{})
	var explore func(curr string)
	explore = func(curr string) {
		if len(curr) > limit {
			return
		}
		if _, ok := uniqueResults[curr]; ok {
			return
		}
		uniqueResults[curr] = struct{}{}
		for _, b := range buttons {
			explore(doOp(curr, b))
		}
	}

	explore("0")

	for k := range uniqueResults {
		num, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}
		result += num
	}

	return result
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	rawStrings := strings.Fields(string(input))
	buttons := make([]string, len(rawStrings))
	for i, b := range rawStrings {
		buttons[i] = strings.Trim(b, "[]")
	}
	// fmt.Println(buttons)
	fmt.Println(combOfThree(buttons))
	fmt.Println(limitedDigit(buttons, 4))
}
