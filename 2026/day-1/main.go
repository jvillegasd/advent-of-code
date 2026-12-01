package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
)

func main() {
	freq := make(map[int]int)
	answer := 0
	answer_part_2 := 0

	file, err := os.Open("2026/day-1/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		freq[id] = freq[id] + 1
	}

	id_order := slices.Collect(maps.Keys(freq))
	sort.Slice(id_order, func(i, j int) bool { return freq[id_order[i]] > freq[id_order[j]] })
	answer = id_order[0] * id_order[1] * id_order[2]

	n := len(id_order) - 1
	answer_part_2 = id_order[n] * id_order[n-1] * id_order[n-2]

	fmt.Println("Part 1:", answer)
	fmt.Println("Part 2:", answer_part_2)
}
