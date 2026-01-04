package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/everybody-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/task"
)

type ComplexNumber struct {
	Real      int
	Imaginary int
}

func (lhs ComplexNumber) ToString() string {
	return fmt.Sprintf("[%d,%d]", lhs.Real, lhs.Imaginary)
}

func (lhs ComplexNumber) Add(rhs ComplexNumber) ComplexNumber {
	return ComplexNumber{
		lhs.Real + rhs.Real,
		lhs.Imaginary + rhs.Imaginary,
	}
}

func (lhs ComplexNumber) Multiply(rhs ComplexNumber) ComplexNumber {
	return ComplexNumber{
		lhs.Real*rhs.Real - lhs.Imaginary*rhs.Imaginary,
		lhs.Real*rhs.Imaginary + lhs.Imaginary*rhs.Real,
	}
}

func (lhs ComplexNumber) Divide(rhs ComplexNumber) ComplexNumber {
	return ComplexNumber{
		lhs.Real / rhs.Real,
		lhs.Imaginary / rhs.Imaginary,
	}
}

func parseInput(fileName string) ComplexNumber {
	line := seq.First(files.Lines(inputs.Inputs, fileName))

	trimmed := strings.TrimPrefix(line, "A=[")
	trimmed = strings.TrimSuffix(trimmed, "]")

	parts := strings.Split(trimmed, ",")

	a, _ := strconv.Atoi(parts[0])
	b, _ := strconv.Atoi(parts[1])

	return ComplexNumber{a, b}
}

func solvePart1() string {
	input := parseInput("everybody_codes_e2025_q02_p1.txt")

	result := ComplexNumber{
		Real:      0,
		Imaginary: 0,
	}

	for i := 0; i < 3; i++ {
		result = result.Multiply(result)
		result = result.Divide(ComplexNumber{Real: 10, Imaginary: 10})
		result = result.Add(input)
	}

	return result.ToString()
}

func solvePart2() string {
	input := parseInput("everybody_codes_e2025_q02_p2.txt")

	opposite := input.Add(ComplexNumber{
		Real:      1000,
		Imaginary: 1000,
	})

	sum := 0

	for row := input.Imaginary; row <= opposite.Imaginary; row += 10 {
		for col := input.Real; col <= opposite.Real; col += 10 {
			result := ComplexNumber{Real: 0, Imaginary: 0}

			isEngraved := true

			for i := 0; i < 100; i++ {
				result = result.Multiply(result)
				result = result.Divide(ComplexNumber{Real: 100000, Imaginary: 100000})
				result = result.Add(ComplexNumber{Real: col, Imaginary: row})

				isEngraved = result.Real > -1000000 &&
					result.Real < 1000000 &&
					result.Imaginary > -1000000 &&
					result.Imaginary < 1000000
			}

			if isEngraved {
				sum++
			}
		}
	}

	return fmt.Sprintf("%d", sum)
}

func solvePart3() string {
	input := parseInput("everybody_codes_e2025_q02_p2.txt")

	opposite := input.Add(ComplexNumber{
		Real:      1000,
		Imaginary: 1000,
	})

	sum := 0

	picture := make([][]bool, 1001)
	for i := range picture {
		picture[i] = make([]bool, 1001)
	}

	for row := input.Imaginary; row <= opposite.Imaginary; row += 1 {
		for col := input.Real; col <= opposite.Real; col += 1 {
			result := ComplexNumber{Real: 0, Imaginary: 0}

			isEngraved := true

			for i := 0; i < 100; i++ {
				result = result.Multiply(result)
				result = result.Divide(ComplexNumber{Real: 100000, Imaginary: 100000})
				result = result.Add(ComplexNumber{Real: col, Imaginary: row})

				isEngraved = result.Real > -1000000 &&
					result.Real < 1000000 &&
					result.Imaginary > -1000000 &&
					result.Imaginary < 1000000
			}

			if isEngraved {
				sum++
				picture[row-input.Imaginary][col-input.Real] = true
			}
		}
	}

	img := image.NewGray(image.Rect(0, 0, 1001, 1001))
	for y := 0; y < 1001; y++ {
		for x := 0; x < 1001; x++ {
			if picture[y][x] {
				img.SetGray(x, y, color.Gray{Y: 255})
			} else {
				img.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}

	outputFile, err := os.Create("quest2_part3_output.png")
	if err != nil {
		log.Fatalf("Failed to create output file: %v", err)
	}
	defer func(outputFile *os.File) {
		if closeErr := outputFile.Close(); closeErr != nil {
			log.Printf("Failed to close output file: %v", closeErr)
		}
	}(outputFile)

	if err = png.Encode(outputFile, img); err != nil {
		log.Fatalf("Failed to encode PNG: %v", err)
	}

	log.Println("Output written to quest2_part3_output.png")

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
