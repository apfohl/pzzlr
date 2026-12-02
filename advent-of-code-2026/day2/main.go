package main

import (
	"fmt"

	"github.com/apfohl/pzzlr/advent-of-code-2026/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	path := "roygbv"
	position := 0
	steps := 0

	for _, r := range files.Runes(inputs.Inputs, "day02.txt") {
		count := 0

		for {
			position = (position + 1) % len(path)
			count++

			if rune(path[position]) == r {
				break
			}
		}

		steps += count
	}

	return fmt.Sprintf("%v", steps)
}

func solvePart2() string {
	waypoints := make(map[rune]int)

	for _, r := range files.Runes(inputs.Inputs, "day02.txt") {
		waypoints[r]++
	}

	sum := waypoints['r'] * 6
	sum += 5 + (waypoints['v']-1)*6
	sum += 4 + (waypoints['g']-1)*6
	sum += 5 + (waypoints['y']-1)*6
	sum += 5 + (waypoints['o']-1)*6

	return fmt.Sprintf("%v", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
