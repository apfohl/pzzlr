package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type Shape [][]int

type Region struct {
	width  int
	height int
	shapes []int
}

const (
	StateShapeIndex = iota
	StateShape
	StateRegion
)

func parseInput() ([]Shape, []Region) {
	shapes := make([]Shape, 0)
	regions := make([]Region, 0)

	parserState := StateShapeIndex
	var currentShape Shape
	for _, line := range files.Lines(inputs.Inputs, "day12.txt") {
		parts := strings.Split(line, ":")
		if len(parts) == 2 && len(parts[1]) != 0 {
			parserState = StateRegion
		}

		switch parserState {
		case StateShapeIndex:
			currentShape = make(Shape, 0)
			parserState = StateShape

		case StateShape:
			if len(line) == 0 {
				shapes = append(shapes, currentShape)
				parserState = StateShapeIndex
				continue
			}

			row := make([]int, len(parts[0]))
			for i, char := range parts[0] {
				switch char {
				case '#':
					row[i] = 1
				default:
					row[i] = 0
				}
			}

			currentShape = append(currentShape, row)

		case StateRegion:
			region := Region{shapes: make([]int, 0)}

			size := strings.Split(parts[0], "x")
			region.width, _ = strconv.Atoi(size[0])
			region.height, _ = strconv.Atoi(size[1])

			shapeCounts := strings.Split(strings.TrimSpace(parts[1]), " ")
			for _, shapeCount := range shapeCounts {
				count, _ := strconv.Atoi(shapeCount)
				region.shapes = append(region.shapes, count)
			}

			regions = append(regions, region)
		}
	}

	return shapes, regions
}

func (s *Shape) ToString() string {
	res := ""

	for _, row := range *s {
		for _, val := range row {
			if val == 1 {
				res += "#"
			} else {
				res += "."
			}
		}
		res += "|"
	}

	return res
}

func rotate(shape Shape) Shape {
	rows := len(shape)
	cols := len(shape[0])

	newShape := make(Shape, cols)
	for i := range newShape {
		newShape[i] = make([]int, rows)
	}

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			newShape[j][rows-i-1] = shape[i][j]
		}
	}

	return newShape
}

func flip(shape Shape) Shape {
	rows := len(shape)
	cols := len(shape[0])

	newShape := make(Shape, rows)
	for i := range newShape {
		newShape[i] = make([]int, cols)
	}

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			newShape[i][cols-j-1] = shape[i][j]
		}
	}

	return newShape
}

type ShapeSet []Shape

func (s *Shape) ShapeSet() ShapeSet {
	seen := make(map[string]bool)
	orientations := make(ShapeSet, 0)

	current := *s
	for i := 0; i < 4; i++ {
		for j := 0; j < 2; j++ {
			hash := current.ToString()
			if !seen[hash] {
				seen[hash] = true
				orientations = append(orientations, current)
			}

			current = flip(current)
		}

		current = rotate(current)
	}

	return orientations
}

func (s *Shape) CountOccupied() int {
	count := 0
	for _, row := range *s {
		for _, cell := range row {
			if cell == 1 {
				count += 1
			}
		}
	}

	return count
}

func canFit(region Region, sets []ShapeSet) bool {
	area := region.width * region.height
	shapeSum := 0
	for i, shape := range region.shapes {
		shapeSum += sets[i][0].CountOccupied() * shape
	}
	if shapeSum > area {
		// fmt.Printf("Region %v does not fit: %d shapes require %d squares.", region, shapeSum, area)
		return false
	}

	grid := make([][]bool, region.height)
	for i := range grid {
		grid[i] = make([]bool, region.width)
	}

	var toPlace []int
	for index, count := range region.shapes {
		for i := 0; i < count; i++ {
			toPlace = append(toPlace, index)
		}
	}

	slices.SortFunc(toPlace, func(a, b int) int {
		return sets[b][0].CountOccupied() - sets[a][0].CountOccupied()
	})

	return simulate(grid, toPlace, 0, sets)
}

func simulate(grid [][]bool, toPlace []int, index int, sets []ShapeSet) bool {
	if index == len(toPlace) {
		return true
	}

	indexToPlace := toPlace[index]
	orientations := sets[indexToPlace]

	for _, orientation := range orientations {
		height := len(orientation)
		width := len(orientation[0])

		for row := 0; row <= len(grid)-height; row++ {
			for col := 0; col <= len(grid[0])-width; col++ {
				if fits(grid, orientation, row, col) {
					place(grid, orientation, row, col, true)
					if simulate(grid, toPlace, index+1, sets) {
						return true
					}
					place(grid, orientation, row, col, false)
				}
			}
		}
	}

	return false
}

func fits(grid [][]bool, orientation Shape, row int, col int) bool {
	for i := 0; i < len(orientation); i++ {
		for j := 0; j < len(orientation[0]); j++ {
			if orientation[i][j] == 1 && grid[row+i][col+j] {
				return false
			}
		}
	}

	return true
}

func place(grid [][]bool, orientation Shape, row int, col int, value bool) {
	for i := 0; i < len(orientation); i++ {
		for j := 0; j < len(orientation[0]); j++ {
			if orientation[i][j] == 1 {
				grid[row+i][col+j] = value
			}
		}
	}
}

func solvePart1() string {
	shapes, regions := parseInput()

	allShapeSets := make([]ShapeSet, 0)
	for _, shape := range shapes {
		allShapeSets = append(allShapeSets, shape.ShapeSet())
	}

	count := 0
	for _, region := range regions {
		if canFit(region, allShapeSets) {
			count += 1
		}
	}

	return fmt.Sprintf("%d", count)
}

func main() {
	fmt.Print(task.Run(task.Parts{
		solvePart1,
	}))
}
