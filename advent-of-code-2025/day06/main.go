package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	numbers := make([][]int, 0)
	operations := make([]string, 0)

	for _, line := range files.Lines(inputs.Inputs, "day06.txt") {
		numbersInLine := make([]int, 0)

		done := false
		for s := range strings.SplitSeq(line, " ") {
			if len(s) == 0 {
				continue
			}

			if strings.Contains("+*", s) {
				done = true
				operations = append(operations, s)
			} else {
				number, _ := strconv.Atoi(s)
				numbersInLine = append(numbersInLine, number)
			}
		}

		if !done {
			numbers = append(numbers, numbersInLine)
		}
	}

	result := 0

	for i, operation := range operations {
		sum := numbers[0][i]

		for _, number := range numbers[1:] {
			switch operation {
			case "+":
				sum += number[i]
			case "*":
				sum *= number[i]
			}
		}

		result += sum
	}

	return fmt.Sprintf("%d", result)
}

func solvePart2() string {
	lines := make([]string, 0)

	for _, line := range files.Lines(inputs.Inputs, "day06.txt") {
		lines = append(lines, line)
	}

	numbers := lines[:len(lines)-1]
	operations := lines[len(lines)-1]

	operands := make([]int, 0)
	results := make([]int, 0)

	for i := len(operations) - 1; i >= 0; i-- {
		number := make([]uint8, 0)

		for _, n := range numbers {
			if n[i] == ' ' {
				continue
			}

			number = append(number, n[i])
		}

		operand, _ := strconv.Atoi(string(number))
		operands = append(operands, operand)

		if operations[i] != ' ' {
			result := operands[0]

			switch operations[i] {
			case '+':
				for _, op := range operands[1:] {
					result += op
				}
			case '*':
				for _, op := range operands[1:] {
					result *= op
				}
			}

			operands = make([]int, 0)
			results = append(results, result)
			i--
		}
	}

	sum := 0
	for _, result := range results {
		sum += result
	}

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
