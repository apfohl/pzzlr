package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/apfohl/pzzlr/advent-of-code-2026/inputs"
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

func threeMostCommon(numbers []int) int {
	result := make(map[int]int)

	for _, number := range numbers {
		result[number] += 1
	}

	keys := slices.SortedFunc(maps.Keys(result), func(a, b int) int {
		return cmp.Compare(result[b], result[a])
	})

	return keys[0] * keys[1] * keys[2]
}

func threeLeastCommon(numbers []int) int {
	result := make(map[int]int)

	for _, number := range numbers {
		result[number] += 1
	}

	keys := slices.SortedFunc(maps.Keys(result), func(a, b int) int {
		return cmp.Compare(result[a], result[b])
	})

	return keys[0] * keys[1] * keys[2]
}

func threeCommon(numbers []int, predicate func(m map[int]int) func(int, int) int) int {
	result := make(map[int]int)

	for _, number := range numbers {
		result[number] += 1
	}

	keys := slices.SortedFunc(maps.Keys(result), predicate(result))

	return keys[0] * keys[1] * keys[2]
}

func solvePart1() string {
	most := func(m map[int]int) func(int, int) int {
		return func(a, b int) int {
			return cmp.Compare(m[b], m[a])
		}
	}

	return fmt.Sprintf("%v", threeCommon(parseNumbers(), most))
}

func solvePart2() string {
	least := func(m map[int]int) func(int, int) int {
		return func(a, b int) int {
			return cmp.Compare(m[a], m[b])
		}
	}

	return fmt.Sprintf("%v", threeCommon(parseNumbers(), least))
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
