package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("./Inputs/input3.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var grid []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
		grid = append(grid, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	sum := 0
	for i, v := range grid {
		for i2 := range v {
			sum += countSquares(grid, i2, i)
		}
	}
	fmt.Println(sum)
	sum = 0
	for i, v := range grid {
		for i2 := range v {
			sum += countSquaresRotated(grid, i2, i)
		}
	}
	fmt.Println(sum)

}

func countSquares(grid []string, x int, y int) int {
	if grid[y][x] != '#' {
		return 0
	}
	count := 0
	dist := 1
	for i := x + 1; i < len(grid[y]); i++ {
		if dist+y >= len(grid) {
			return count
		}
		if grid[y][i] == '#' {
			if grid[y+dist][i] == '#' && grid[y+dist][x] == '#' {
				count += 1
			}
		}
		dist += 1
	}
	return count
}

func countSquaresRotated(grid []string, x int, y int) int {
	if grid[y][x] != '#' {
		return 0
	}
	count := 0

	for dist := 1; dist < len(grid)+len(grid[0]); dist++ {
		for j := 0; j < dist; j++ {
			dx := j
			dy := dist - j
			if y+dy < len(grid) &&
				y+dx < len(grid) &&
				y+dy+dx < len(grid) &&
				x+dx < len(grid[0]) &&
				x-dy >= 0 &&
				x+dx-dy >= 0 {
				if grid[y+dy][x+dx] == '#' && grid[y+dx][x-dy] == '#' && grid[y+dy+dx][x+dx-dy] == '#' {
					count++
				}
			}
		}
	}
	return count
}
