package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2026/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	path := "roygbv"
	position := 0
	steps := 0

	for _, r := range files.Runes(inputs.Inputs, "day02.txt") {
		count := 0

		for {
			position = (position + 1) % len(path)
			count++

			if rune(path[position]) == r {
				break
			}
		}

		steps += count
	}

	return fmt.Sprintf("%v", steps)
}

func solvePart2() string {
	waypoints := make(map[rune]int)

	for _, r := range files.Runes(inputs.Inputs, "day02.txt") {
		waypoints[r]++
	}

	sum := waypoints['r'] * 6
	sum += 5 + (waypoints['v']-1)*6
	sum += 4 + (waypoints['g']-1)*6
	sum += 5 + (waypoints['y']-1)*6
	sum += 5 + (waypoints['o']-1)*6

	return fmt.Sprintf("%v", sum)
}

// Every instruction can move the robot at most len(path) steps.
// By visiting colors in reverse order and grouping identical colors,
// the transition losses accumulate to the loss of the last visited color.
// Thus, the total distance is the maximum possible distance minus
// the largest loss, regardless of missing intermediate colors.
func solvePart3() string {
	path := "roygbv"
	size := len(path)

	distance := 0
	loss := 0

	for _, r := range files.Runes(inputs.Inputs, "day02.txt") {
		index := strings.IndexRune(path, r)

		distance += size
		loss = max(loss, (size-index)%size)
	}

	return strconv.Itoa(distance - loss)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
