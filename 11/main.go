package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getInput() map[string][]string {
	graph := make(map[string][]string)
	scn := bufio.NewScanner(os.Stdin)
	for scn.Scan() {
		line := strings.TrimSpace(scn.Text())
		from := line[:3]
		var to []string
		for dst := range strings.SplitSeq(line[5:], " ") {
			to = append(to, dst)
		}
		graph[from] = to
	}
	return graph
}

func countPathsA(graph map[string][]string, from string) int {
	if from == "out" {
		return 1
	}
	paths := 0
	for _, to := range graph[from] {
		paths += countPathsA(graph, to)
	}
	return paths
}

func partA(graph map[string][]string) int {
	return countPathsA(graph, "you")
}

var cache map[string][4]int

func countPathsB(graph map[string][]string, from string) (int, int, int, int) {
	// none, dac, fft, dac+fft
	if v, ok := cache[from]; ok {
		return v[0], v[1], v[2], v[3]
	}
	if from == "out" {
		return 1, 0, 0, 0
	}
	none, dac, fft, dacfft := 0, 0, 0, 0
	for _, to := range graph[from] {
		n, d, f, df := countPathsB(graph, to)
		none += n
		dac += d
		fft += f
		dacfft += df
	}
	switch from {
	case "dac":
		dac = none
		dacfft = fft
	case "fft":
		fft = none
		dacfft = dac
	}

	cache[from] = [4]int{none, dac, fft, dacfft}
	return none, dac, fft, dacfft
}

func partB(graph map[string][]string) int {
	cache = make(map[string][4]int)
	_, _, _, dacfft := countPathsB(graph, "svr")
	return dacfft
}

func main() {
	graph := getInput()
	// fmt.Println(partA(graph))
	fmt.Println(partB(graph))
}
