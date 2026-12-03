package main

import (
	"bufio"
	"fmt"
	"os"
)

func getInstructions() string {
	scn := bufio.NewScanner(os.Stdin)

	for scn.Scan() {
		line := scn.Text()
		return line
	}

	return ""
}

func main() {
	waypoints := make(map[rune]int)
	for i, r := range "roygbv" {
		waypoints[r] = i
	}
	ins := getInstructions()
	pos, dist := 0, 0

	for _, r := range ins {
		if pos < waypoints[r] {
			dist += waypoints[r] - pos
		} else {
			dist += 6 - (pos - waypoints[r])
		}
		pos = waypoints[r]
	}

	fmt.Println("Part A: ", dist)

	count := make(map[rune]int)
	for _, r := range ins {
		if v, ok := count[r]; ok {
			count[r] = v + 1
		} else {
			count[r] = 1
		}
	}

	distB := 0
	pos = 0
	for _, r := range "rvbgyo" {
		if v, ok := count[r]; ok && v > 0 {
			if pos == 0 && r == 'r' {
				distB += 6
			} else if pos == 0 && r != 'r' {
				distB += waypoints[r]
			} else {
				distB += 6 - (pos - waypoints[r])
			}
			distB += (v - 1) * 6
			pos = waypoints[r]
		}
	}
	fmt.Println("Parb B: ", distB)
}
