package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type Point struct {
	x int
	y int
}

type Area struct {
	point1 int
	point2 int
	area   int
}

type Line struct {
	point1 Point
	point2 Point
}

func loadPoints() []Point {
	points := make([]Point, 0)

	for _, line := range files.Lines(inputs.Inputs, "day09.txt") {
		parts := strings.Split(line, ",")

		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])

		points = append(points, Point{x, y})
	}

	return points
}

func calculateArea(lsh Point, rhs Point) int {
	area := (math.Abs(float64(rhs.x-lsh.x)) + 1) * (math.Abs(float64(rhs.y-lsh.y)) + 1)
	return int(area)
}

func solvePart1() string {
	points := loadPoints()

	areas := make([]Area, 0)
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			areas = append(areas, Area{i, j, calculateArea(points[i], points[j])})
		}
	}

	slices.SortFunc(areas, func(lhs, rhs Area) int {
		return cmp.Compare(lhs.area, rhs.area)
	})

	return fmt.Sprintf("%d", areas[len(areas)-1].area)
}

func isPointStrictlyInsideSegment(p int, start int, end int) bool {
	minVal := start
	maxVal := end
	if start > end {
		minVal = end
		maxVal = start
	}
	return p > minVal && p < maxVal
}

func areaIntersectsLine(p1 Point, p2 Point, line Line) bool {
	minX := p1.x
	maxX := p2.x
	if p1.x > p2.x {
		minX = p2.x
		maxX = p1.x
	}

	minY := p1.y
	maxY := p2.y
	if p1.y > p2.y {
		minY = p2.y
		maxY = p1.y
	}

	// Check if line is vertical
	if line.point1.x == line.point2.x {
		lineX := line.point1.x
		// Line must be strictly inside the rectangle horizontally
		if !isPointStrictlyInsideSegment(lineX, minX, maxX) {
			return false
		}

		// Check if line overlaps with rectangle vertically
		lineMinY := line.point1.y
		lineMaxY := line.point2.y
		if line.point1.y > line.point2.y {
			lineMinY = line.point2.y
			lineMaxY = line.point1.y
		}

		// Intersects if there's any vertical overlap
		return !(lineMaxY < minY || lineMinY > maxY)
	}

	// Check if line is horizontal
	if line.point1.y == line.point2.y {
		lineY := line.point1.y
		// Line must be strictly inside the rectangle vertically
		if !isPointStrictlyInsideSegment(lineY, minY, maxY) {
			return false
		}

		// Check if line overlaps with rectangle horizontally
		lineMinX := line.point1.x
		lineMaxX := line.point2.x
		if line.point1.x > line.point2.x {
			lineMinX = line.point2.x
			lineMaxX = line.point1.x
		}

		// Intersects if there's any horizontal overlap
		return !(lineMaxX < minX || lineMinX > maxX)
	}

	return false
}

func solvePart2() string {
	points := loadPoints()

	lines := make([]Line, 0)
	for _, point := range points {
		for _, p := range points {
			if p.x == point.x && p.y < point.y {
				lines = append(lines, Line{point, p})
			}

			if p.y == point.y && p.x < point.x {
				lines = append(lines, Line{point, p})
			}
		}
	}

	areas := make([]Area, 0)
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			areas = append(areas, Area{i, j, calculateArea(points[i], points[j])})
		}
	}

	slices.SortFunc(areas, func(lhs, rhs Area) int {
		return cmp.Compare(lhs.area, rhs.area)
	})

	validAreas := make([]Area, 0)
	for _, area := range areas {
		p1 := points[area.point1]
		p2 := points[area.point2]

		valid := true
		for _, line := range lines {
			if areaIntersectsLine(p1, p2, line) {
				valid = false
				break
			}
		}

		if valid {
			validAreas = append(validAreas, area)
		}
	}

	if len(validAreas) > 0 {
		area := validAreas[len(validAreas)-1]
		return fmt.Sprintf("%d", area.area)
	}
	return ""
}

func main() {
	fmt.Print(task.Run(task.Parts{
		solvePart1,
		solvePart2,
	}))
}
