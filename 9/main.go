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

type Line struct {
	Pos   int
	Start int
	Stop  int
	Dir   int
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

func getLine(v1 Vertex, v2 Vertex) Line {
	if v1.X == v2.X {
		if v1.Y < v2.Y {
			return Line{v1.X, v1.Y, v2.Y, 1}
		} else {
			return Line{v1.X, v2.Y, v1.Y, -1}
		}
	} else {
		if v1.X < v2.X {
			return Line{v1.Y, v1.X, v2.X, 1}
		} else {
			return Line{v1.Y, v2.X, v1.X, -1}
		}
	}
}

func parallel(line Line, dir int) Line {
	// simplification
	if line.Start+1 >= line.Stop {
		return Line{-1, 0, 0, 0}
	}
	return Line{line.Pos + dir, line.Start + 1, line.Stop - 1, line.Dir}
}

func cleanUp(edges []Line, outers []Line) {
	for _, e := range edges {
		for i, o := range outers {
			if e.Pos != o.Pos || e.Stop < o.Start || e.Start > o.Stop {
				continue
			}
			if e.Start <= o.Start && e.Stop >= o.Stop {
				outers[i] = Line{-1, 0, 0, 0}
			} else if e.Start > o.Start && e.Stop < o.Stop {
				outers[i] = Line{o.Pos, o.Start, e.Start - 1, o.Dir}
				outers = append(outers, Line{o.Pos, e.Stop + 1, o.Stop, o.Dir})
			} else if e.Stop < o.Stop {
				outers[i] = Line{o.Pos, e.Stop + 1, o.Stop, o.Dir}
			} else {
				outers[i] = Line{o.Pos, o.Start, e.Start - 1, o.Dir}
			}
		}
	}
}

func overlaps(xmin, xmax, ymin, ymax int, hlines []Line) bool {
	for _, line := range hlines {
		if line.Pos >= ymin && line.Pos <= ymax && line.Stop >= xmin && line.Start <= xmax {
			return true
		}
	}
	return false
}

func main() {
	vs := getInput()
	var hEdges, vEdges, hOuters, vOuters []Line
	lastDir := 1
	outDir := -1
	horizontal := false

	for i := range len(vs) {
		line := getLine(vs[i%len(vs)], vs[(i+1)%len(vs)])
		nextOutDir := -outDir * line.Dir * lastDir
		outDir = nextOutDir

		if horizontal {
			hEdges = append(hEdges, line)
			hOuters = append(hOuters, parallel(line, outDir))
		} else {
			vEdges = append(vEdges, line)
			vOuters = append(vOuters, parallel(line, outDir))
		}

		horizontal = !horizontal
		lastDir = line.Dir
	}

	cleanUp(hEdges, hOuters)
	cleanUp(vEdges, vOuters)

	maxArea := 0
	for i := range len(vs) {
		for j := i + 1; j < len(vs); j++ {
			xMin, xMax := min(vs[i].X, vs[j].X), max(vs[i].X, vs[j].X)
			yMin, yMax := min(vs[i].Y, vs[j].Y), max(vs[i].Y, vs[j].Y)

			if !overlaps(xMin, xMax, yMin, yMax, hOuters) && !overlaps(yMin, yMax, xMin, xMax, vOuters) {
				maxArea = max(maxArea, (xMax-xMin+1)*(yMax-yMin+1))
			}
		}
	}
	fmt.Println(maxArea)
}
