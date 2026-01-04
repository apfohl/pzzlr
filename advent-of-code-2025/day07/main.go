package main

import (
	"fmt"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	lines := files.Lines(inputs.Inputs, "day07.txt")

	field := make([][]rune, 0)

	for _, line := range lines {
		field = append(field, []rune(line))
	}

	count := 0

	for i, runes := range field {
		for j, r := range runes {
			if r == 'S' {
				field[i+1][j] = '|'
			}

			if r == '^' && field[i-1][j] == '|' {
				count++
			}

			if r == '^' {
				field[i][j-1] = '|'
				field[i][j+1] = '|'
			}

			if i > 0 && field[i][j] == '.' && field[i-1][j] == '|' {
				field[i][j] = '|'
			}
		}
	}

	return fmt.Sprintf("%d", count)
}

func simulate(field [][]rune, memory *map[[2]int]int, row, col int) int {
	if row < 0 || row > len(field)-1 {
		return 0
	}

	if col < 0 || col > len(field[row])-1 {
		return 0
	}

	if row == len(field)-1 {
		return 1
	}

	key := [2]int{row, col}
	if v, ok := (*memory)[key]; ok {
		return v
	}

	var v int
	if field[row][col] == '^' {
		v = simulate(field, memory, row+1, col-1) + simulate(field, memory, row+1, col+1)
	} else {
		v = simulate(field, memory, row+1, col)
	}

	(*memory)[key] = v

	return v
}

func solvePart2() string {
	lines := files.Lines(inputs.Inputs, "day07.txt")

	field := make([][]rune, 0)
	for _, line := range lines {
		field = append(field, []rune(line))
	}

	memory := make(map[[2]int]int)

	count := 0
	for col, r := range field[0] {
		if r == 'S' {
			count = simulate(field, &memory, 1, col)
			break
		}
	}

	return fmt.Sprintf("%d", count)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
