package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func parseBits(l string) []bool {
	bits := make([]bool, len(l)-2)
	for i := range bits {
		if l[i+1] == '#' {
			bits[i] = true
		}
	}
	return bits
}

func parseNums(block string) []int {
	var nums []int
	for pos := range strings.SplitSeq(block[1:len(block)-1], ",") {
		num, _ := strconv.Atoi(pos)
		nums = append(nums, num)
	}
	return nums
}

type Task struct {
	lights  []bool
	toggles [][]int
	joltage [10]int
	length  int
}

func getInput() []Task {
	var tasks []Task

	scn := bufio.NewScanner(os.Stdin)
	for scn.Scan() {
		line := scn.Text()
		blocks := strings.Split(strings.TrimSpace(line), " ")
		lights := parseBits(blocks[0])
		var toggles [][]int
		for _, block := range blocks[1 : len(blocks)-1] {
			toggles = append(toggles, parseNums(block))
		}
		var joltage [10]int
		for i, n := range parseNums(blocks[len(blocks)-1]) {
			joltage[i] = n
		}
		tasks = append(tasks, Task{lights, toggles, joltage, len(lights)})
	}
	return tasks
}

func allZero(joltage [10]int) bool {
	for _, jolt := range joltage {
		if jolt != 0 {
			return false
		}
	}
	return true
}

func allEven(joltage [10]int) bool {
	for _, jolt := range joltage {
		if jolt%2 != 0 || jolt < 0 {
			return false
		}
	}
	return true
}

func div2(joltage [10]int) [10]int {
	for i := range 10 {
		joltage[i] /= 2
	}
	return joltage
}

var cache map[[10]int]int

func zeroJolates(joltages [10]int, toggles [][]int) int {
	if val, ok := cache[joltages]; ok {
		return val
	}
	if allZero(joltages) {
		return 0
	}
	result := 1000000

	for i := range 1 << len(toggles) {
		nextJolt := joltages

		switched := 0
		for j, toggle := range toggles {
			if i&(1<<j) != 0 {
				// toggle j is in 'on' state
				switched++
				for _, t := range toggle {
					nextJolt[t]--
				}
			}
		}
		if allEven(nextJolt) {
			result = min(result, switched+2*zeroJolates(div2(nextJolt), toggles))
		}
	}
	cache[joltages] = result
	return result
}

func solveB(task Task) int {
	cache = make(map[[10]int]int)
	return zeroJolates(task.joltage, task.toggles)
}

func solveA(task Task) int {
	res := 1000000

	for i := range 1 << len(task.toggles) {
		// consider all combinations of toggles on/off
		lights := make([]bool, len(task.lights))
		copy(lights, task.lights)

		switched := 0
		for j, toggle := range task.toggles {
			if i&(1<<j) != 0 {
				// toggle j is in 'on' state
				switched++
				for _, t := range toggle {
					lights[t] = !lights[t]
				}
			}
		}
		if !slices.Contains(lights, true) {
			res = min(res, switched)
		}
	}

	return res
}

func partB(tasks []Task) int {
	res := 0
	for _, task := range tasks {
		res += solveB(task)
	}
	return res
}

func partA(tasks []Task) int {
	res := 0
	for _, task := range tasks {
		res += solveA(task)
	}
	return res
}

func main() {
	tasks := getInput()
	// fmt.Println(partA(tasks))
	fmt.Println(tasks)
	fmt.Println(partB(tasks))
}
