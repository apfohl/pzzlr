package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/task"
)

func calculateSum(limitTwo bool) string {
	line := seq.First(files.Lines(inputs.Inputs, "day02.txt"))
	ranges := seq.Split(line, ',')

	sum := 0

	for r := range ranges {
		parts := strings.Split(r, "-")
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])

		for number := start; number <= end; number++ {
			if containsUniqueSequences(number, limitTwo) {
				sum += number
			}
		}
	}

	return fmt.Sprintf("%d", sum)
}

func containsUniqueSequences(number int, limitTwo bool) bool {
	n := strconv.Itoa(number)

outer:
	for tokenLength := 1; tokenLength <= len(n)/2; tokenLength++ {
		if len(n)%tokenLength != 0 || len(n)/tokenLength > 2 && limitTwo {
			continue
		}

		token := n[:tokenLength]
		boundary := len(n)
		increment := len(token)
		for j := tokenLength; j < boundary; j += increment {
			if n[j:j+tokenLength] != token {
				continue outer
			}
		}

		return true
	}

	return false
}

func solvePart1() string {
	return calculateSum(true)
}

func solvePart2() string {
	return calculateSum(false)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
