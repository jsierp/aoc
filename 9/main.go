package main

import (
	"bufio"
	"fmt"
	"os"
)

type Vertex struct {
	X int
	Y int
}

func getInput() []Vertex {
	scn := bufio.NewScanner(os.Stdin)
	var vs []Vertex

	for scn.Scan() {
		line := scn.Text()
		var a, b int
		fmt.Sscanf(line, "%d,%d", &a, &b)
		vs = append(vs, Vertex{a, b})
	}
	return vs
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func partA(vs []Vertex) int {
	maxArea := 0
	for i := range len(vs) {
		for j := i + 1; j < len(vs); j++ {
			maxArea = max(maxArea, (abs(vs[i].X-vs[j].X)+1)*(abs(vs[i].Y-vs[j].Y)+1))
		}
	}

	return maxArea
}

func main() {
	vs := getInput()
	fmt.Println(len(vs))
	fmt.Println(partA(vs))
}
