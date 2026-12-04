package main

import (
	"fmt"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2026/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func checkForLength(barcode string, length int) bool {
	seen := make([]byte, length)

	for i := range barcode {
		character := barcode[i]

		if character == '?' {
			continue
		}

		position := i % length

		if seen[position] != 0 && seen[position] != character {
			return false
		}

		seen[position] = character
	}

	return true
}

func check(barcode string) int {
	for length := 1; length <= len(barcode); length++ {
		if checkForLength(barcode, length) {
			return length
		}
	}

	return len(barcode)
}

func solvePart1() string {
	instructions := 0
	for _, barcode := range files.Lines(inputs.Inputs, "day4.txt") {
		instructions += check(barcode)
	}

	return fmt.Sprint(instructions)
}

func solvePart2() string {
	var builder strings.Builder
	for _, line := range files.Lines(inputs.Inputs, "day4.txt") {
		builder.WriteString(line)
	}

	return fmt.Sprint(check(builder.String()))
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
