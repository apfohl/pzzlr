package main

import (
	"fmt"
	"strconv"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/task"
)

func concat(a, b int) int {
	return a*10 + b
}

func solvePart1() string {
	lines := files.Lines(inputs.Inputs, "day03.txt")
	numbers := seq.Map(lines, func(key int, value string) (int, []int) {
		var result []int

		for _, char := range value {
			number, _ := strconv.Atoi(string(char))
			result = append(result, number)
		}

		return key, result
	})

	sum := 0

	for _, number := range numbers {
		result := -1

		for i := 0; i < len(number)-1; i++ {
			for j := i + 1; j < len(number); j++ {
				current := concat(number[i], number[j])
				if current > result {
					result = current
				}
			}
		}

		sum += result
	}

	return fmt.Sprintf("%d", sum)
}

func calculate(number []int) int64 {
	const choose = 12
	n := len(number)
	result := make([]int, choose)
	start := 0

	for j := 0; j < choose; j++ {
		remaining := choose - j
		maxIdx := n - remaining

		bestDigit := -1
		bestPos := start

		for i := start; i <= maxIdx; i++ {
			if number[i] > bestDigit {
				bestDigit = number[i]
				bestPos = i

				if bestDigit == 9 {
					break
				}
			}
		}

		result[j] = bestDigit
		start = bestPos + 1
	}

	var value int64
	for _, v := range result {
		value = value*10 + int64(v)
	}

	return value
}

func solvePart2() string {
	lines := files.Lines(inputs.Inputs, "day03.txt")
	numbers := seq.Map(lines, func(key int, value string) (int, []int) {
		var result []int

		for _, char := range value {
			number, _ := strconv.Atoi(string(char))
			result = append(result, number)
		}

		return key, result
	})

	var sum int64

	for _, number := range numbers {
		sum += calculate(number)
	}

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
