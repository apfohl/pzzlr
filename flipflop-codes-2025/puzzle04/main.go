package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func abs(i int) int {
	if i < 0 {
		return -i
	}

	return i
}

func solvePart1() string {
	posX, posY := 0, 0
	sum := 0

	for _, line := range files.Lines(inputs.Inputs, "puzzle04.txt") {
		parts := strings.Split(line, ",")

		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])

		stepsX := abs(x - posX)
		stepsY := abs(y - posY)

		sum += stepsX + stepsY

		posX = x
		posY = y
	}

	return fmt.Sprintf("%d", sum)
}

func solvePart2() string {
	lastX, lastY := 0, 0
	sum := 0

	for _, line := range files.Lines(inputs.Inputs, "puzzle04.txt") {
		parts := strings.Split(line, ",")

		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])

		distX := abs(x - lastX)
		distY := abs(y - lastY)

		if distX < distY {
			sum += distY
		} else {
			sum += distX
		}

		lastX = x
		lastY = y
	}

	return fmt.Sprintf("%d", sum)
}

type point struct {
	x, y int
}

func solvePart3() string {
	points := make([]point, 0)
	for _, line := range files.Lines(inputs.Inputs, "puzzle04.txt") {
		parts := strings.Split(line, ",")

		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])

		points = append(points, point{x, y})
	}

	slices.SortFunc(points, func(a, b point) int {
		aDist := a.x + a.y
		bDist := b.x + b.y

		if aDist > bDist {
			return 1
		}

		if aDist < bDist {
			return -1
		}

		return 0
	})

	last := point{}
	sum := 0

	for _, p := range points {
		distX := abs(p.x - last.x)
		distY := abs(p.y - last.y)

		if distX < distY {
			sum += distY
		} else {
			sum += distX
		}

		last = p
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
