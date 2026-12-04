// SPDX-License-Identifier: MIT-0
// License-Filename: LICENSE
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func input() string {
	cwd, _ := os.Getwd()
	path := filepath.Join(cwd, "input.txt")
	fmt.Println(path)
	input, _ := os.ReadFile(path)
	return string(input)
}

func waypoint(color rune) int {
	switch color {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}
	return -1

}

func distance(input string) int {
	last, total := 0, 0
	for _, v := range input {
		curr := waypoint(v)
		dis := curr - last
		if dis > 0 {
			total += dis
		} else if dis < 0 {
			total += (6 - last) + curr
		} else {
			total += 6
		}
		last = curr
	}
	return total
}

func part_one(input string) {
	distance := distance(input)
	fmt.Println(distance)
}

func part_two(input string) {
	waypoints := make(map[rune]int, 6)
	for _, v := range input {
		if _, found := waypoints[v]; !found {
			waypoints[v] = 1
		} else {
			waypoints[v] += 1
		}
	}
	seq := fmt.Sprintf("%v%v%v%v%v%v", strings.Repeat("r", waypoints['r']),
		strings.Repeat("v", waypoints['v']),
		strings.Repeat("b", waypoints['b']),
		strings.Repeat("g", waypoints['g']),
		strings.Repeat("y", waypoints['y']),
		strings.Repeat("o", waypoints['o']),
	)
	distance := distance(seq)
	fmt.Println(distance)
}

func main() {
	input := input()
	part_one(input)
	part_two(input)
}
