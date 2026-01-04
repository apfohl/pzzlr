package main

import (
	"fmt"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type pos struct {
	x int
	y int
}

func markRoll(floor [][]rune, y int, x int) (bool, pos) {
	if floor[y][x] != '@' {
		return false, pos{}
	}

	positions := make([]pos, 0)

	if y-1 >= 0 && x-1 >= 0 {
		positions = append(positions, pos{x - 1, y - 1})
	}

	if y-1 >= 0 {
		positions = append(positions, pos{x, y - 1})
	}

	if y-1 >= 0 && x+1 < len(floor[y-1]) {
		positions = append(positions, pos{x + 1, y - 1})
	}

	if x-1 >= 0 {
		positions = append(positions, pos{x - 1, y})
	}

	if x+1 < len(floor[y]) {
		positions = append(positions, pos{x + 1, y})
	}

	if y+1 < len(floor) && x-1 >= 0 {
		positions = append(positions, pos{x - 1, y + 1})
	}
	if y+1 < len(floor) {
		positions = append(positions, pos{x, y + 1})
	}

	if y+1 < len(floor) && x+1 < len(floor[y+1]) {
		positions = append(positions, pos{x + 1, y + 1})
	}

	sum := 0

	for _, position := range positions {
		if floor[position.y][position.x] == '@' {
			sum += 1
		}
	}

	if sum < 4 {
		return true, pos{x, y}
	}

	return false, pos{}
}

func solvePart1() string {
	floor := make([][]rune, 0)

	lines := files.Lines(inputs.Inputs, "day04.txt")
	for _, line := range lines {
		row := make([]rune, len(line))

		for i, char := range line {
			row[i] = char
		}

		floor = append(floor, row)
	}

	sum := 0

	for y, row := range floor {
		for x := range row {
			if marked, _ := markRoll(floor, y, x); marked {
				sum += 1
			}
		}
	}

	return fmt.Sprintf("%d", sum)
}

func solvePart2() string {
	floor := make([][]rune, 0)

	lines := files.Lines(inputs.Inputs, "day04.txt")
	for _, line := range lines {
		row := make([]rune, len(line))

		for i, char := range line {
			row[i] = char
		}

		floor = append(floor, row)
	}

	moved := true
	sum := 0

	for moved {
		moved = false

		var removedRolls []pos

		for y, row := range floor {
			for x := range row {
				if mov, position := markRoll(floor, y, x); mov {
					removedRolls = append(removedRolls, position)
					moved = true
				}
			}
		}

		for _, position := range removedRolls {
			floor[position.y][position.x] = '.'
		}

		sum += len(removedRolls)
	}

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
