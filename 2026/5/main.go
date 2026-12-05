package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Operator int

const (
	App Operator = iota
	Mul
	Div
	Rep
	Oct
	Rem
)

type Button struct {
	op Operator
	a  int
	b  int
}

// Input: [9] [3] [0->4] [/3] [*6] [bksp] [*9] [oct] [1->9]
// Test input: [9] [*9] [/2] [1->9] [oct] [bksp]
func getButtons() []Button {
	return []Button{
		{App, 9, 0},
		{Mul, 9, 0},
		{Div, 2, 0},
		{Rep, 1, 9},
		{Oct, 0, 0},
		{Rem, 0, 0},
	}
	// return []Button{
	// 	{App, 9, 0},
	// 	{App, 3, 0},
	// 	{Rep, 0, 4},
	// 	{Div, 3, 0},
	// 	{Mul, 6, 0},
	// 	{Rem, 0, 0},
	// 	{Mul, 9, 0},
	// 	{Oct, 0, 0},
	// 	{Rep, 1, 9},
	// }

}

func replace(n int, a int, b int) int {
	res, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(n), strconv.Itoa(a), strconv.Itoa(b)))
	return res
}

func octal(n int) int {
	if n == 0 {
		return 0
	}
	return octal(n/8)*10 + n%8
}

func press(b Button, n int) int {
	switch b.op {
	case App:
		return n*10 + b.a
	case Mul:
		return n * b.a
	case Div:
		return n / b.a
	case Rep:
		return replace(n, b.a, b.b)
	case Oct:
		return octal(n)
	case Rem:
		return n / 10
	}
	return 0
}

func main() {
	buttons := getButtons()
	numbers := make(map[int]struct{})
	numbers[0] = struct{}{}

	for range 3 {
		nextNumbers := make(map[int]struct{})
		for n := range numbers {
			for _, b := range buttons {
				nextNumbers[press(b, n)] = struct{}{}
			}
		}
		numbers = nextNumbers
	}

	resA := 0
	for n := range numbers {
		resA += n
	}

	fmt.Println("Part A:", resA)

	added := true
	for added {
		added = false
		for n := range numbers {
			for _, b := range buttons {
				val := press(b, n)
				if _, ok := numbers[val]; !ok && val < 10_000 {
					numbers[val] = struct{}{}
					added = true
				}
			}
		}
	}

	resB := 0
	for n := range numbers {
		resB += n
	}
	fmt.Println("Part B:", resB)
}
