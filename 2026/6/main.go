package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Graph map[int]map[int]struct{}

func getGraph() Graph {
	graph := make(Graph)

	scn := bufio.NewScanner(os.Stdin)

	for scn.Scan() {
		line := scn.Text()
		vals := strings.Split(line, "-")
		n, _ := strconv.Atoi(vals[0])
		edges := strings.Split(vals[1], ",")

		if _, ok := graph[n]; !ok {
			graph[n] = make(map[int]struct{})
		}
		for _, e := range edges {
			ei, _ := strconv.Atoi(e)
			graph[n][ei] = struct{}{}
			if _, ok := graph[ei]; !ok {
				graph[ei] = make(map[int]struct{})
			}
			graph[ei][n] = struct{}{}
		}
	}

	return graph
}

func getCorners(graph Graph) []int {
	var corners []int
	for g := range graph {
		if len(graph[g]) == 2 {
			corners = append(corners, g)
		}
	}
	return corners
}

func main() {
	graph := getGraph()

	queue := getCorners(graph)
	visited := make(map[int]struct{})
	for n := range queue {
		visited[n] = struct{}{}
	}

	for i := range len(graph) {
		n := queue[i]
		for e := range graph[n] {
			if _, ok := visited[e]; !ok {
				queue = append(queue, e)
				visited[e] = struct{}{}
			}
		}
	}

	fmt.Println(len(queue))
	fmt.Println("Part A:", queue[len(queue)-1])

}
