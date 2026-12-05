package main

import (
	"fmt"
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

func main() {
	fmt.Println(doOp("0", "9"))
	fmt.Println(doOp("9", "9"))
	fmt.Println(doOp("808", "8->1"))
	fmt.Println(doOp("0", "0->8"))
}
