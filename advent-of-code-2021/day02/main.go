package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2021/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	position := 0
	depth := 0

	for _, line := range files.Lines(inputs.Inputs, "day02.txt") {
		parts := strings.Split(line, " ")
		direction := parts[0]
		steps, _ := strconv.Atoi(parts[1])

		switch direction {
		case "forward":
			position += steps
		case "down":
			depth += steps
		case "up":
			depth -= steps
		}
	}

	return fmt.Sprintf("%d", position*depth)
}

func solvePart2() string {
	position := 0
	depth := 0
	aim := 0

	for _, line := range files.Lines(inputs.Inputs, "day02.txt") {
		parts := strings.Split(line, " ")
		direction := parts[0]
		steps, _ := strconv.Atoi(parts[1])

		switch direction {
		case "forward":
			position += steps
			depth += aim * steps
		case "down":
			aim += steps
		case "up":
			aim -= steps
		}
	}

	return fmt.Sprintf("%d", position*depth)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
