package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func getNums() []int {
	var res []int
	scn := bufio.NewScanner(os.Stdin)

	for scn.Scan() {
		line := scn.Text()
		num, _ := strconv.Atoi(line)
		res = append(res, num)
	}

	return res
}

func popFrequent(cnt map[int]int, least bool) int {
	var vmax int
	if least {
		vmax = 1000
	} else {
		vmax = 0
	}

	numMax := 0

	for num, v := range cnt {
		if (!least && vmax < v) || (least && vmax > v) {
			vmax = v
			numMax = num
		}
	}
	delete(cnt, numMax)
	return numMax
}

func main() {
	nums := getNums()
	cnt := make(map[int]int)
	for _, n := range nums {
		if _, ok := cnt[n]; ok {
			cnt[n] += 1
		} else {
			cnt[n] = 0
		}
	}
	fmt.Println("Part A: ", popFrequent(cnt, false)*popFrequent(cnt, false)*popFrequent(cnt, false))
	fmt.Println("Part B: ", popFrequent(cnt, true)*popFrequent(cnt, true)*popFrequent(cnt, true))
}
