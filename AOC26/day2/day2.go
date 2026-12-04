package main

import (
	"fmt"
	"log"
	"os"
)

var m = map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5} //array of values in order
var counts = map[byte]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}

func main() {

	cur := 1 //current position
	var cur_point byte = 'r'
	sum := 0 // how far we have moved

	data, err := os.ReadFile("Inputs/input2.txt")
	if err != nil {
		log.Fatal(err)
	}
	// for _, v := range data {
	// 	next_pos := m[v]
	// 	diff := next_pos - cur
	// 	if diff <= 0 {
	// 		diff += 6
	// 	}
	// 	sum = sum + diff
	// 	cur = next_pos
	// }

	for _, v := range data {
		counts[v] += 1

	}
	printCounts()
	for cur != 0 {
		cur, cur_point = nextBestDist(cur_point)
		sum += cur
	}
	fmt.Printf("%d", sum)
}

func printCounts() {
	for key, val := range counts {
		fmt.Printf("%c: %d\n", key, val)
	}
}

func distance(start byte, end byte) int {
	cur_pos := m[start]
	end_pos := m[end]
	diff := end_pos - cur_pos
	if diff <= 0 {
		diff += 6
	}
	return diff
}

func nextBestDist(curAt byte) (int, byte) {
	bestDist := 0
	var bestDistKey byte
	for key, val := range counts {
		if val == 0 {
			continue
		}
		if distance(curAt, key) > bestDist {
			bestDist = distance(curAt, key)
			bestDistKey = key
		}
	}
	counts[bestDistKey] -= 1
	return bestDist, bestDistKey
}
