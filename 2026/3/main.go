package main

import (
	"bufio"
	"fmt"
	"os"
)

func getGrid() []string {
	scn := bufio.NewScanner(os.Stdin)
	var grid []string

	for scn.Scan() {
		line := scn.Text()
		grid = append(grid, line)
	}

	return grid
}

func diag(grid []string, i int, j int) int {
	count := 0
	for d := 1; i+d < len(grid) && j+d < len(grid[0]); d++ {
		if grid[i+d][j+d] == '#' && grid[i+d][j] == '#' && grid[i][j+d] == '#' {
			count += 1
		}
	}
	return count
}

func corner(grid []string, i int, j int) int {
	count := 0
	for k := 0; i+k < len(grid); k++ {
		for l := 1; j+l < len(grid[0]); l++ {
			if i+l >= len(grid) || j-k < 0 || i+k+l >= len(grid) || j+l-k < 0 {
				continue
			}
			if grid[i+k][j+l] == '#' && grid[i+l][j-k] == '#' && grid[i+k+l][j+l-k] == '#' {
				count += 1
			}
		}
	}
	return count
}

func main() {
	grid := getGrid()

	resA := 0
	for i := range len(grid) {
		for j := range len(grid) {
			if grid[i][j] == '#' {
				resA += diag(grid, i, j)
			}
		}
	}
	fmt.Println("Part A:", resA)

	resB := 0
	for i := range len(grid) {
		for j := range len(grid) {
			if grid[i][j] == '#' {
				resB += corner(grid, i, j)
			}
		}
	}
	fmt.Println("Part B:", resB)
}
