package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

var waypoints = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func getNextMove(currentWP, nextWP rune) int {
	from := waypoints[currentWP]
	to := waypoints[nextWP]
	n := len(waypoints)

	d := (to - from + n) % n
	if d == 0 {
		d = n
	}

	return d
}

func main() {
	paths := []string{}

	answer := 0

	file, err := os.Open("2026/day-2/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		paths = append(paths, line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for _, path := range paths {
		pos := 'r'
		for _, nextWP := range path {
			answer += getNextMove(pos, nextWP)
			pos = nextWP
		}
	}

	fmt.Println("Part 1:", answer)
}
