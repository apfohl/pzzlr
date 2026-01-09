package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	bushes := make(map[string]int)
	mostCount := 0
	mostBush := ""

	for _, line := range files.Lines(inputs.Inputs, "puzzle03.txt") {
		bushes[line]++

		count, _ := bushes[line]
		if count > mostCount {
			mostCount = count
			mostBush = line
		}
	}

	log.Printf("%d", mostCount)

	return mostBush
}

func solvePart2() string {
	greenCount := 0

	for _, line := range files.Lines(inputs.Inputs, "puzzle03.txt") {
		parts := strings.Split(line, ",")

		red, _ := strconv.Atoi(parts[0])
		green, _ := strconv.Atoi(parts[1])
		blue, _ := strconv.Atoi(parts[2])

		if red == blue || green == blue || red == green {
			continue
		}

		if green > blue && green > red {
			greenCount++
		}
	}

	return fmt.Sprintf("%d", greenCount)
}

func solvePart3() string {
	sum := 0

	for _, line := range files.Lines(inputs.Inputs, "puzzle03.txt") {
		parts := strings.Split(line, ",")

		red, _ := strconv.Atoi(parts[0])
		green, _ := strconv.Atoi(parts[1])
		blue, _ := strconv.Atoi(parts[2])

		if red == blue || green == blue || red == green {
			sum += 10
			continue
		}

		if green > blue && green > red {
			sum += 2
		}

		if blue > red && blue > green {
			sum += 4
		}

		if red > green && red > blue {
			sum += 5
		}
	}

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
