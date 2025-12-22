package main

import (
	"fmt"
	"strconv"
)

func isInvalid(n int) bool {
	s := strconv.Itoa(n)

	for i := 1; i <= 5; i++ {
		if len(s) > i && len(s)%i == 0 {
			repeats := true
			for j := 1; j < len(s)/i; j++ {
				if s[:i] != s[j*i:(j+1)*i] {
					repeats = false
					break
				}
			}
			if repeats {
				return true
			}
		}
	}

	return false
}

func main() {
	res := 0
	for {
		var start, end int
		_, err := fmt.Scanf("%d-%d", &start, &end)
		if err != nil {
			break
		}

		for i := start; i <= end; i++ {
			if isInvalid(i) {
				res += i
			}
		}

	}
	fmt.Println(res)
}
