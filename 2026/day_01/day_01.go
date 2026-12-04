// SPDX-License-Identifier: MIT-0
// License-Filename: LICENSE
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func input() ([]int, map[int]int) {
	cwd, _ := os.Getwd()
	path := filepath.Join(cwd, "input.txt")
	fmt.Println(path)
	input, _ := os.ReadFile(path)
	input_str := strings.Fields(string(input))
	ids := make(map[int]int, len(input_str))
	for _, v := range input_str {
		id, _ := strconv.Atoi(v)
		_, found := ids[id]
		if !found {
			ids[id] = 1
		} else {
			ids[id] += 1
		}
	}
	keys := make([]int, 0, len(ids))
	for key := range ids {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return ids[keys[i]] > ids[keys[j]] })
	return keys, ids
}

func part_one(keys []int, ids map[int]int) {
	result := 1
	for _, v := range keys[:3] {
		result *= v
	}
	fmt.Println(result)
}

func part_two(keys []int, ids map[int]int) {
	result := 1
	for _, v := range keys[len(keys)-3:] {
		result *= v
	}
	fmt.Println(result)
}

func main() {
	keys, ids := input()
	part_one(keys, ids)
	part_two(keys, ids)
}
