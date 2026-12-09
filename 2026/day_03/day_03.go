// SPDX-License-Identifier: MIT-0
// License-Filename: LICENSE
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

func input() ([]rune, int) {
	cwd, _ := os.Getwd()
	path := filepath.Join(cwd, "input.txt")
	input, _ := os.ReadFile(path)
	clean := strings.ReplaceAll(string(input), "\n", "")
	return []rune(clean), int(math.Sqrt(float64(len(clean))))
}

func square(input []rune, a, dis, length int) bool {
	return input[a] == '#' &&
		input[a+dis] == '#' &&
		input[(dis*length)+a] == '#' &&
		input[(dis*length)+a+dis] == '#'
}

func part_one(input []rune, length int) int {
	squares := 0
	row := length - 1
	for a := 0; a < (length*length)-length-1; a++ {
		for dis := 1; dis < int(math.Min(float64(length-(a%length)), float64(row)+1)); dis++ {
			if square(input, a, dis, length) {
				squares += 1
			}
		}
		if (a%length)+1 == length-1 {
			a++
			row--
		}
	}
	return squares
}

func main() {
	input, length := input()
	fmt.Println(part_one(input, length))
}
