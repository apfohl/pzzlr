package main

import (
	"fmt"
	"os"

	"github.com/apfohl/pzzlr/advent-of-code-2026/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func forrest() [][]bool {
	var forrest [][]bool

	for _, line := range files.Lines(inputs.Inputs, "day03.txt") {
		row := make([]bool, len(line))

		for i, character := range line {
			switch character {
			case '.':
				row[i] = false
			case '#':
				row[i] = true
			}
		}

		forrest = append(forrest, row)
	}

	return forrest
}

func solvePart1() string {
	forrest := forrest()

	squares := 0

	for edgeSize := 1; edgeSize < len(forrest); edgeSize++ {
		for y := 0; y < len(forrest)-edgeSize; y++ {
			for x := 0; x < len(forrest)-edgeSize; x++ {
				upperLeft := forrest[y][x]
				upperRight := forrest[y][x+edgeSize]
				lowerLeft := forrest[y+edgeSize][x]
				lowerRight := forrest[y+edgeSize][x+edgeSize]

				if upperLeft && upperRight && lowerLeft && lowerRight {
					squares++
				}
			}
		}
	}

	return fmt.Sprint(squares)
}

type point struct {
	x, y int
}

type square struct {
	upperLeft  point
	upperRight point
	lowerLeft  point
	lowerRight point
}

func rotate(s square) square {
	return square{
		upperLeft: point{
			x: s.upperLeft.x + 1,
			y: s.upperLeft.y,
		},
		upperRight: point{
			x: s.upperRight.x,
			y: s.upperRight.y + 1,
		},
		lowerLeft: point{
			x: s.lowerLeft.x,
			y: s.lowerLeft.y - 1,
		},
		lowerRight: point{
			x: s.lowerRight.x - 1,
			y: s.lowerRight.y,
		},
	}
}

func printSquare(s square) {
	corners := map[[2]int]bool{
		{s.upperLeft.x, s.upperLeft.y}:   true,
		{s.upperRight.x, s.upperRight.y}: true,
		{s.lowerLeft.x, s.lowerLeft.y}:   true,
		{s.lowerRight.x, s.lowerRight.y}: true,
	}

	for y := s.upperLeft.y; y <= s.lowerRight.y; y++ {
		for x := s.lowerLeft.x; x <= s.upperRight.x; x++ {
			if corners[[2]int{x, y}] {
				fmt.Fprint(os.Stderr, "#")
			} else {
				fmt.Fprint(os.Stderr, ".")
			}
		}
		fmt.Fprintln(os.Stderr)
	}
	fmt.Fprintln(os.Stderr)
}

func checkSquare(forrest [][]bool, s square) bool {
	return forrest[s.upperLeft.y][s.upperLeft.x] && forrest[s.upperRight.y][s.upperRight.x] && forrest[s.lowerLeft.y][s.lowerLeft.x] && forrest[s.lowerRight.y][s.lowerRight.x]
}

func solvePart2() string {
	forrest := forrest()

	squares := 0

	for edgeSize := 1; edgeSize < len(forrest); edgeSize++ {
		for y := 0; y < len(forrest)-edgeSize; y++ {
			for x := 0; x < len(forrest)-edgeSize; x++ {
				s := square{
					upperLeft: point{
						x: x,
						y: y,
					},
					upperRight: point{
						x: x + edgeSize,
						y: y,
					},
					lowerLeft: point{
						x: x,
						y: y + edgeSize,
					},
					lowerRight: point{
						x: x + edgeSize,
						y: y + edgeSize,
					},
				}

				for range edgeSize {
					if checkSquare(forrest, s) {
						squares++
					}

					s = rotate(s)
				}
			}
		}
	}

	return fmt.Sprint(squares)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
