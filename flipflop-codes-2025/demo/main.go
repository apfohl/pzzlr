package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	sum := 0
	for _, line := range files.Lines(inputs.Inputs, "demo.txt") {
		number, _ := strconv.Atoi(line)

		sum += number
	}

	return fmt.Sprintf("%d", sum)
}

func solvePart2() string {
	sum := 0
	count := 0
	for _, line := range files.Lines(inputs.Inputs, "demo.txt") {
		number, _ := strconv.Atoi(line)

		sum += number
		count++
	}

	average := float64(sum) / float64(count)

	return fmt.Sprintf("%.0f", average)
}

func solvePart3() string {
	numberCounts := make(map[int]int)
	digitCounts := make(map[int]int)

	mostCommonCount := 0
	mostCommonNumber := -1
	leastCommonCount := int(^uint(0) >> 1)
	leastCommonDigit := -1

	for _, line := range files.Lines(inputs.Inputs, "demo.txt") {
		number, _ := strconv.Atoi(line)

		numberCounts[number]++

		for _, character := range line {
			digit := int(character - '0')
			digitCounts[digit]++
		}
	}

	for number, count := range numberCounts {
		if count > mostCommonCount {
			mostCommonCount = count
			mostCommonNumber = number
		}
	}

	for digit, count := range digitCounts {
		if count < leastCommonCount {
			leastCommonCount = count
			leastCommonDigit = digit
		}
	}

	log.Printf("most common number: %d (%d times)", mostCommonNumber, mostCommonCount)
	log.Printf("least common digit: %d (%d times)", leastCommonDigit, leastCommonCount)

	return fmt.Sprintf("%d%d", mostCommonNumber, leastCommonDigit)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
