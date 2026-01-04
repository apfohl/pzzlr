package main

import (
	"fmt"
	"log"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/task"
)

type direction string

const (
	left  direction = "L"
	right direction = "R"
)

func parseLine(_ int, line string) (direction, int) {
	if len(line) < 2 {
		log.Printf("Invalid line format: %s", line)
		return "", 0
	}

	steps := 0
	_, err := fmt.Sscanf(line[1:], "%d", &steps)
	if err != nil {
		log.Printf("Failed to parse steps from line %s: %v", line, err)
		return "", 0
	}

	return direction(line[0:1]), steps
}

func solvePart1() string {
	position := 50
	zeroCount := 0
	for dir, steps := range seq.Map(files.Lines(inputs.Inputs, "day01.txt"), parseLine) {
		switch dir {
		case left:
			position = (position - steps + 100) % 100
		case right:
			position = (position + steps) % 100
		}

		if position == 0 {
			zeroCount++
		}
	}

	return fmt.Sprintf("%d", zeroCount)
}

func step(start int, dir direction, steps int) (int, int) {
	position := start
	zeroCount := 0

	switch dir {
	case left:
		for i := 0; i < steps; i++ {
			position = (position - 1 + 100) % 100

			if position == 0 {
				zeroCount++
			}
		}
	case right:
		for i := 0; i < steps; i++ {
			position = (position + 1) % 100

			if position == 0 {
				zeroCount++
			}
		}
	}

	return position, zeroCount
}

func solvePart2() string {
	position := 50
	zeroCount := 0
	for dir, steps := range seq.Map(files.Lines(inputs.Inputs, "day01.txt"), parseLine) {
		var zero int
		position, zero = step(position, dir, steps)
		zeroCount += zero
	}

	return fmt.Sprintf("%d", zeroCount)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
