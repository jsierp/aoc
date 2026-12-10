package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getBarcodes() []string {
	scn := bufio.NewScanner(os.Stdin)
	var barcodes []string

	for scn.Scan() {
		line := scn.Text()
		barcodes = append(barcodes, line)
	}

	return barcodes
}

func covers(b string, i int) bool {
	ins := make([]rune, i)

	for j, r := range b {
		if ins[j%i] != 0 {
			if r != '?' && r != ins[j%i] {
				return false
			}
		} else if r != '?' {
			ins[j%i] = r
		}
	}

	return true
}

func main() {
	barcodes := getBarcodes()

	resA := 0
	for _, b := range barcodes {
		for i := 1; i <= len(barcodes); i++ {
			if covers(b, i) {
				resA += i
				break
			}
		}
	}
	fmt.Println("Part A:", resA)

	barcode := strings.Join(barcodes, "")
	for i := 1; i < len(barcode); i++ {
		if covers(barcode, i) {
			fmt.Println("Part B:", i)
			break
		}
	}
}
