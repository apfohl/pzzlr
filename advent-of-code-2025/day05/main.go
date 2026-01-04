package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type Range struct {
	start int
	end   int
}

func isInRange(range_ Range, ingredient int) bool {
	return ingredient >= range_.start && ingredient <= range_.end
}

func solvePart1() string {
	lines := files.Lines(inputs.Inputs, "day05.txt")

	ranges := make([]Range, 0)
	ingredients := make([]int, 0)

	parsingRanges := true
	for _, line := range lines {
		if len(line) == 0 {
			parsingRanges = false
			continue
		}

		if parsingRanges {
			parts := strings.Split(line, "-")
			start, _ := strconv.Atoi(parts[0])
			end, _ := strconv.Atoi(parts[1])

			ranges = append(ranges, Range{start, end})
		} else {
			ingredient, _ := strconv.Atoi(line)
			ingredients = append(ingredients, ingredient)
		}
	}

	sum := 0

ings:
	for _, ingredient := range ingredients {
		for _, r := range ranges {
			if isInRange(r, ingredient) {
				sum += 1
				continue ings
			}
		}
	}

	return fmt.Sprintf("%d", sum)
}

func solvePart2() string {
	lines := files.Lines(inputs.Inputs, "day05.txt")

	ranges := make([]Range, 0)

	for _, line := range lines {
		if len(line) == 0 {
			break
		}

		parts := strings.Split(line, "-")
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])

		ranges = append(ranges, Range{start, end})
	}

	sort.Slice(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })

	results := make([]Range, 0, len(ranges))
	for _, current := range ranges {
		if len(results) == 0 {
			results = append(results, current)
			continue
		}

		last := &results[len(results)-1]
		if current.start <= last.end+1 {
			if current.end > last.end {
				last.end = current.end
			}
			continue
		}

		results = append(results, current)
	}

	sum := 0

	for _, result := range results {
		sum += result.end - result.start + 1
	}

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
