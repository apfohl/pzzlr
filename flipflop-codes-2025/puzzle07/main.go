package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type Grid struct {
	X int
	Y int
	Z int
}

func parseGrids() []Grid {
	grids := make([]Grid, 0)

	for _, line := range files.Lines(inputs.Inputs, "puzzle07.txt") {
		parts := strings.Split(line, " ")

		grid := Grid{}
		grid.X, _ = strconv.Atoi(parts[0])
		grid.Y, _ = strconv.Atoi(parts[1])
		grid.Z = grid.X

		grids = append(grids, grid)
	}

	return grids
}

func dp(x int, y int, mx int, my int, memo map[string]int) int {
	key := fmt.Sprintf("%d-%d", x, y)
	if value, ok := memo[key]; ok {
		return value
	}

	if x > mx || y > my {
		return 0
	}

	if x == mx && y == my {
		return 1
	}

	return dp(x+1, y, mx, my, memo) + dp(x, y+1, mx, my, memo)
}

func solvePart1() string {
	sum := 0

	for _, grid := range parseGrids() {
		sum += dp(0, 0, grid.Y-1, grid.X-1, make(map[string]int))
	}

	return fmt.Sprintf("%d", sum)
}

func dp2(x int, y int, z int, mx int, my int, mz int, memo map[string]int) int {
	key := fmt.Sprintf("%d-%d-%d", x, y, z)
	if value, ok := memo[key]; ok {
		return value
	}

	if x > mx || y > my || z > mz {
		return 0
	}

	if x == mx && y == my && z == mz {
		return 1
	}

	sum := dp2(x+1, y, z, mx, my, mz, memo) + dp2(x, y+1, z, mx, my, mz, memo) + dp2(x, y, z+1, mx, my, mz, memo)

	memo[key] = sum

	return sum
}

func solvePart2() string {
	sum := 0

	for _, grid := range parseGrids() {
		sum += dp2(0, 0, 0, grid.Y-1, grid.X-1, grid.Z-1, make(map[string]int))
	}

	return fmt.Sprintf("%d", sum)
}

func sliceToString(slice []int) string {
	var sb strings.Builder
	for i, number := range slice {
		if i > 0 {
			sb.WriteString("-")
		}
		sb.WriteString(strconv.Itoa(number))
	}

	return sb.String()
}

func dp3(start []int, end []int, memo map[string]int) int {
	key := sliceToString(start)
	if value, ok := memo[key]; ok {
		return value
	}

	for i, s := range start {
		if s > end[i] {
			return 0
		}
	}

	finished := true
	for i, s := range start {
		if s == end[i] {
			continue
		}

		finished = false
		break
	}

	if finished {
		return 1
	}

	sum := 0
	for i := range start {
		startCopy := make([]int, len(start))
		copy(startCopy, start)

		startCopy[i] += 1

		sum += dp3(startCopy, end, memo)
	}

	memo[key] = sum

	return sum
}

func solvePart3() string {
	sum := 0

	for _, grid := range parseGrids() {
		starts := make([]int, grid.X)
		ends := make([]int, grid.X)
		for i := 0; i < len(ends); i++ {
			ends[i] = grid.Y - 1
		}

		sum += dp3(starts, ends, make(map[string]int))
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
