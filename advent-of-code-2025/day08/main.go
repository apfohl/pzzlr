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
	x float64
	y float64
	z float64
}

type Distance struct {
	point1 int
	point2 int
	dist   float64
}

type DisjointSet struct {
	parents []int
	sizes   []int
	count   int
}

func NewDisjointSet(n int) DisjointSet {
	parents := make([]int, n)
	for i := range parents {
		parents[i] = i
	}

	sizes := make([]int, n)
	for i := range sizes {
		sizes[i] = 1
	}

	return DisjointSet{
		parents: parents,
		sizes:   sizes,
		count:   n,
	}
}

func (s *DisjointSet) Find(i int) int {
	if s.parents[i] == i {
		return i
	}

	s.parents[i] = s.Find(s.parents[i])
	return s.parents[i]
}

func (s *DisjointSet) Union(i, j int) {
	iRoot := s.Find(i)
	jRoot := s.Find(j)

	if iRoot == jRoot {
		return
	}

	if s.sizes[iRoot] < s.sizes[jRoot] {
		s.parents[iRoot] = jRoot
		s.sizes[jRoot] += s.sizes[iRoot]
	} else {
		s.parents[jRoot] = iRoot
		s.sizes[iRoot] += s.sizes[jRoot]
	}

	s.count--
}

func loadPoints() []Point {
	points := make([]Point, 0)

	for _, line := range files.Lines(inputs.Inputs, "day08.txt") {
		parts := strings.Split(line, ",")

		x, _ := strconv.ParseFloat(parts[0], 64)
		y, _ := strconv.ParseFloat(parts[1], 64)
		z, _ := strconv.ParseFloat(parts[2], 64)

		points = append(points, Point{x, y, z})
	}

	return points
}

func distance(lsh Point, rhs Point) float64 {
	dx := lsh.x - rhs.x
	dy := lsh.y - rhs.y
	dz := lsh.z - rhs.z

	return math.Sqrt(math.Pow(dx, 2) + math.Pow(dy, 2) + math.Pow(dz, 2))
}

func solvePart1() string {
	points := loadPoints()

	distances := make([]Distance, 0)
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			distances = append(distances, Distance{i, j, distance(points[i], points[j])})
		}
	}

	slices.SortFunc(distances, func(lhs, rhs Distance) int {
		return cmp.Compare(lhs.dist, rhs.dist)
	})

	set := NewDisjointSet(len(points))
	for _, d := range distances[:1000] {
		set.Union(d.point1, d.point2)
	}

	sizes := make([]int, 0)
	for i, parent := range set.parents {
		if i == parent {
			sizes = append(sizes, set.sizes[i])
		}
	}

	slices.Sort(sizes)

	product := 1
	for _, factor := range sizes[len(sizes)-3:] {
		product *= factor
	}

	return fmt.Sprintf("%d", product)
}

func solvePart2() string {
	points := loadPoints()

	distances := make([]Distance, 0)
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			distances = append(distances, Distance{i, j, distance(points[i], points[j])})
		}
	}

	slices.SortFunc(distances, func(lhs, rhs Distance) int {
		return cmp.Compare(lhs.dist, rhs.dist)
	})

	set := NewDisjointSet(len(points))
	for _, d := range distances {
		set.Union(d.point1, d.point2)
		if set.count == 1 {
			return fmt.Sprintf("%.0f", points[d.point1].x*points[d.point2].x)
		}
	}
	return ""
}

func main() {
	fmt.Print(task.Run(task.Parts{
		solvePart1,
		solvePart2,
	}))
}
