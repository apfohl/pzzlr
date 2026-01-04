package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"unicode"

	"github.com/apfohl/pzzlr/advent-of-code-2023/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func findFirstAndLastDigit(line string) (rune, rune) {
	var first, last rune

	foundFirst := false

	for _, char := range line {
		if unicode.IsDigit(char) {
			if !foundFirst {
				first = char
				foundFirst = true
			}

			last = char
		}
	}

	return first, last
}

func solvePart1() string {
	lines := files.Lines(inputs.Inputs, "day01.txt")

	sum := uint64(0)

	for _, line := range lines {
		first, last := findFirstAndLastDigit(line)

		number, err := strconv.ParseUint(string([]rune{first, last}), 10, 64)
		if err != nil {
			log.Fatalf("Failed to convert string to uint: %v", err)
		}

		sum += number
	}

	return fmt.Sprintf("%d", sum)
}

var prefixes = []string{
	"one",
	"two",
	"three",
	"four",
	"five",
	"six",
	"seven",
	"eight",
	"nine",
	"zero",
	"1",
	"2",
	"3",
	"4",
	"5",
	"6",
	"7",
	"8",
	"9",
	"0",
}

func normalizePrefix(prefix string, index int) string {
	offset := len(prefixes) / 2

	if index < offset {
		return prefixes[index+offset]
	}

	return prefix
}

func findFirstAndLastNumber(line string) (string, string) {
	var first, last string

	foundFirst := false

	for i := 0; i < len(line); i++ {
		slice := line[i:]

		for p, prefix := range prefixes {
			if strings.HasPrefix(slice, prefix) {
				if !foundFirst {
					first = normalizePrefix(prefix, p)
					foundFirst = true
				}

				last = normalizePrefix(prefix, p)
				break
			}
		}
	}

	return first, last
}

func solvePart2() string {
	lines := files.Lines(inputs.Inputs, "day01.txt")

	sum := uint64(0)

	for _, line := range lines {
		first, last := findFirstAndLastNumber(line)

		number, err := strconv.ParseUint(first+last, 10, 64)
		if err != nil {
			log.Fatalf("Failed to convert string to uint: %v", err)
		}

		sum += number
	}

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
