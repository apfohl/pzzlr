package main

import (
	"fmt"
	"strconv"

	"github.com/apfohl/pzzlr/advent-of-code-2021/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func parseNumbers() []int {
	var numbers []int
	for _, line := range files.Lines(inputs.Inputs, "day01.txt") {
		if num, err := strconv.Atoi(line); err == nil {
			numbers = append(numbers, num)
		}
	}

	return numbers
}

func countIncreases(values []int) int {
	count := 0
	for i := 1; i < len(values); i++ {
		if values[i] > values[i-1] {
			count++
		}
	}

	return count
}

func solvePart1() string {
	return fmt.Sprintf("%d", countIncreases(parseNumbers()))
}

func sumSlice(numbers []int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}

	return sum
}

func solvePart2() string {
	numbers := parseNumbers()

	windowSums := make([]int, 0, len(numbers)-2)
	for i := 0; i < len(numbers)-2; i++ {
		windowSums = append(windowSums, sumSlice(numbers[i:i+3]))
	}

	return fmt.Sprintf("%d", countIncreases(windowSums))
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
