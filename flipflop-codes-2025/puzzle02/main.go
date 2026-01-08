package main

import (
	"fmt"
	"log"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/task"
)

var line = seq.First(files.Lines(inputs.Inputs, "puzzle02.txt"))

func solvePart1() string {
	height := 0
	maxHeight := height
	for _, char := range line {
		switch char {
		case '^':
			height++
		case 'v':
			height--
		}

		if height > maxHeight {
			maxHeight = height
		}
	}

	return fmt.Sprintf("%d", maxHeight)
}

func solvePart2() string {
	height := 0
	maxHeight := height
	currentStep := 0

	for _, char := range line {
		switch char {
		case '^':
			if currentStep < 0 {
				currentStep = 0
			}
			currentStep++
			height += currentStep

		case 'v':
			if currentStep > 0 {
				currentStep = 0
			}
			currentStep--
			height += currentStep
		}

		log.Printf("%d -> %d", currentStep, height)

		if height > maxHeight {
			maxHeight = height
		}
	}

	return fmt.Sprintf("%d", maxHeight)
}

func fib(n int) int {
	if n < 0 {
		n = -n
	}

	if n == 0 {
		return 0
	}

	if n == 1 {
		return 1
	}

	return fib(n-1) + fib(n-2)
}

func solvePart3() string {
	height := 0
	maxHeight := height
	currentStep := 0

	for _, char := range line {
		switch char {
		case '^':
			if currentStep < 0 {
				height -= fib(currentStep)
				currentStep = 0
			}
			currentStep++

		case 'v':
			if currentStep > 0 {
				height += fib(currentStep)
				currentStep = 0
			}
			currentStep--
		}

		log.Printf("%d -> %d", currentStep, height)

		if height > maxHeight {
			maxHeight = height
		}
	}

	return fmt.Sprintf("%d", maxHeight)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
