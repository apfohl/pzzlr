package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"

	"github.com/apfohl/pzzlr/advent-of-code-2024/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type Matrix [][]float64

func NewMatrix() Matrix {
	matrix := make([][]float64, 2)
	matrix[0] = make([]float64, 3)
	matrix[1] = make([]float64, 3)

	return matrix
}

func isInt(f float64) bool {
	const eps = 1e-9
	return math.Abs(f-math.Round(f)) < eps
}

// Solve returns the number of button presses. Cramer's Rule.
func (m Matrix) Solve() (float64, float64, error) {
	const eps = 1e-9

	det := m[0][0]*m[1][1] - m[0][1]*m[1][0]
	if det == 0 {
		return 0, 0, errors.New("no unique solution found")
	}

	x := (m[1][1]*m[0][2] - m[0][1]*m[1][2]) / det
	y := (m[0][0]*m[1][2] - m[1][0]*m[0][2]) / det

	if !isInt(x) || !isInt(y) {
		return 0, 0, errors.New("no integer solution found")
	}

	return x, y, nil
}

func parseButton(line string) (float64, float64) {
	regex := regexp.MustCompile(`X\+(\d+),\s*Y\+(\d+)`)
	matches := regex.FindStringSubmatch(line)
	if matches == nil || len(matches) < 3 {
		log.Fatal("no match")
	}

	x, _ := strconv.Atoi(matches[1])
	y, _ := strconv.Atoi(matches[2])

	return float64(x), float64(y)
}

func parsePrice(line string, two bool) (float64, float64) {
	re := regexp.MustCompile(`Prize:\s*X=(\d+),\s*Y=(\d+)`)
	matches := re.FindStringSubmatch(line)
	if matches == nil || len(matches) < 3 {
		log.Fatal("no match")
	}

	x, _ := strconv.Atoi(matches[1])
	y, _ := strconv.Atoi(matches[2])

	if two {
		x += 10000000000000
		y += 10000000000000
	}

	return float64(x), float64(y)
}

func parseInput(partTwo bool) []Matrix {
	matrices := make([]Matrix, 0)

	currentButton := 1
	currentMatrix := NewMatrix()
	for _, line := range files.Lines(inputs.Inputs, "day13.txt") {
		if line == "" {
			continue
		}

		if currentButton > 0 {
			if currentButton == 1 {
				currentMatrix[0][0], currentMatrix[1][0] = parseButton(line)
				currentButton = 2
			} else {
				currentMatrix[0][1], currentMatrix[1][1] = parseButton(line)
				currentButton = 0
			}

			continue
		}

		currentMatrix[0][2], currentMatrix[1][2] = parsePrice(line, partTwo)
		matrices = append(matrices, currentMatrix)
		currentMatrix = NewMatrix()
		currentButton = 1
	}

	return matrices
}

func calculateSum(matrices []Matrix) float64 {
	sum := 0.0
	for _, matrix := range matrices {
		x, y, err := matrix.Solve()
		if err != nil {
			log.Println(err)
		} else {
			sum += x*3 + y
		}
	}

	return sum
}

func solvePart1() string {
	matrices := parseInput(false)
	sum := calculateSum(matrices)

	return fmt.Sprintf("%.0f", sum)
}

func solvePart2() string {
	matrices := parseInput(true)
	sum := calculateSum(matrices)

	return fmt.Sprintf("%.0f", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
