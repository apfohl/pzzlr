package main

import (
	"fmt"

	"github.com/apfohl/pzzlr/advent-of-code-2021/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func parseCounts() [][2]int {
	counts := make([][2]int, 12)
	for _, line := range files.Lines(inputs.Inputs, "day03.txt") {
		for i, c := range line {
			if c == '0' {
				counts[i][0]++
			} else {
				counts[i][1]++
			}
		}
	}

	return counts
}

func solvePart1() string {
	gamma := 0
	epsilon := 0

	for i, count := range parseCounts() {
		if count[0] > count[1] {
			gamma += 1 << (11 - i)
		} else {
			epsilon += 1 << (11 - i)
		}
	}

	return fmt.Sprintf("%d", gamma*epsilon)
}

func findRating(lines []string, oxygen bool) int64 {
	current := lines
	for index := 0; len(current) > 1; index++ {
		ones := 0
		for _, line := range current {
			if line[index] == '1' {
				ones++
			}
		}

		var target byte
		if oxygen {
			if ones >= len(current)-ones {
				target = '1'
			} else {
				target = '0'
			}
		} else {
			if ones < len(current)-ones {
				target = '1'
			} else {
				target = '0'
			}
		}

		filtered := make([]string, 0)
		for _, line := range current {
			if line[index] == target {
				filtered = append(filtered, line)
			}
		}
		current = filtered
	}

	var result int64
	_, _ = fmt.Sscanf(current[0], "%b", &result)

	return result
}

func solvePart2() string {
	lines := make([]string, 0)
	for _, line := range files.Lines(inputs.Inputs, "day03.txt") {
		lines = append(lines, line)
	}

	oxygen := findRating(lines, true)
	co2 := findRating(lines, false)

	return fmt.Sprintf("%d", oxygen*co2)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
