package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"fmt"
	"sort"
)

func main() {
	var id_order []int
	freq := make(map[int]int)
	answer := 0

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
		if freq[id] == 1 {
			id_order = append(id_order, id)
		}
	}

	sort.Slice(id_order, func(i, j int) bool { return freq[id_order[i]] > freq[id_order[j]] })
	answer = id_order[0] * id_order[1] * id_order[2]

	fmt.Println("Part 1:", answer)
}
