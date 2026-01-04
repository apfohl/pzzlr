package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/everybody-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type Instruction struct {
	Direction rune
	Distance  int
}

func parseInput(fileName string) ([]string, []Instruction) {
	var names []string
	var instructions []Instruction

	parsingNames := true
	for _, line := range files.Lines(inputs.Inputs, fileName) {
		if line == "" {
			parsingNames = false
			continue
		}

		if parsingNames {
			names = strings.Split(line, ",")

			continue
		}

		for _, value := range strings.Split(line, ",") {
			distance, _ := strconv.Atoi(value[1:])

			instructions = append(instructions, Instruction{
				Direction: rune(value[0]),
				Distance:  distance,
			})
		}
	}

	return names, instructions
}

func solvePart1() string {
	names, instructions := parseInput("everybody_codes_e2025_q01_p1.txt")

	position := 0
	for _, instruction := range instructions {
		switch instruction.Direction {
		case 'L':
			position -= instruction.Distance
			if position < 0 {
				position = 0
			}

		case 'R':
			position += instruction.Distance
			if position > len(names)-1 {
				position = len(names) - 1
			}
		}
	}

	return names[position]
}

func solvePart2() string {
	names, instructions := parseInput("everybody_codes_e2025_q01_p2.txt")

	n := len(names)

	position := 0
	for _, instruction := range instructions {
		switch instruction.Direction {
		case 'L':
			position = (position - instruction.Distance + n) % n

		case 'R':
			position = (position + instruction.Distance) % n
		}
	}

	return names[position]
}

func swap(names []string, i, j int) {
	names[i], names[j] = names[j], names[i]
}

func solvePart3() string {
	names, instructions := parseInput("everybody_codes_e2025_q01_p3.txt")

	n := len(names)

	for _, instruction := range instructions {
		step := instruction.Distance % n

		switch instruction.Direction {
		case 'L':
			swap(names, 0, (n-step)%n)

		case 'R':
			swap(names, 0, step)
		}
	}

	return names[0]
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
