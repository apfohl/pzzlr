package main

import (
	"fmt"
	"strings"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	count := 0

	for _, line := range files.Lines(inputs.Inputs, "puzzle01.txt") {
		count += len(line) / 2
	}

	return fmt.Sprintf("%d", count)
}

func solvePart2() string {
	count := 0

	for _, line := range files.Lines(inputs.Inputs, "puzzle01.txt") {
		c := len(line) / 2

		if c%2 == 0 {
			count += c
		}
	}

	return fmt.Sprintf("%d", count)
}

func solvePart3() string {
	count := 0

	for _, line := range files.Lines(inputs.Inputs, "puzzle01.txt") {
		c := len(line) / 2

		if !strings.Contains(line, "e") {
			count += c
		}
	}

	return fmt.Sprintf("%d", count)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
