package main

import (
	"fmt"

	"github.com/93rdmogila/ap-1as-defense/task1/isbn"
)

func main() {
	isbns := []string{
		"0306406152",
		"0-306-40615-2",
		"0306406153",
		"123456789X",
		"123456789x",
		"12345X7890",
		"030640615",
	}

	for _, code := range isbns {
		if isbn.Valid10(code) {
			fmt.Printf("%-14s valid\n", code)
		} else {
			fmt.Printf("%-14s invalid\n", code)
		}
	}

	inputs := []string{
		"030640615",
		"123456789",
		"12345678a",
	}

	for _, in := range inputs {
		digit, ok := isbn.CheckDigit(in)
		if !ok {
			fmt.Printf("check digit for %s: invalid input\n", in)
		} else {
			fmt.Printf("check digit for %s is %c\n", in, digit)
		}
	}
}
