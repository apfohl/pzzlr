package main

import (
	"fmt"
	"strings"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/task"
)

type Tunnel struct {
	Start  int
	End    int
	Letter string
}

func solvePart1() string {
	line := seq.First(files.Lines(inputs.Inputs, "puzzle05.txt"))

	tunnels := make(map[int32]*Tunnel)
	for i, letter := range line {
		if t, found := tunnels[letter]; found {
			t.End = i
		} else {
			tunnels[letter] = &Tunnel{
				Start:  i,
				Letter: string(letter),
			}
		}
	}

	sum := 0
	current := tunnels[int32(line[0])]
	lastEnd := -2
loop:
	for {
		sum += current.End - current.Start

		switch lastEnd {
		case current.Start - 1:
			if current.End == len(line)-1 {
				break loop
			}

			lastEnd = current.End
			next := int32(line[current.End+1])
			current = tunnels[next]
		case current.End - 1:
			lastEnd = current.Start
			next := int32(line[current.Start+1])
			current = tunnels[next]
		default:
			lastEnd = current.End
			next := int32(line[current.End+1])
			current = tunnels[next]
		}
	}

	return fmt.Sprintf("%d", sum)
}

func solvePart2() string {
	line := seq.First(files.Lines(inputs.Inputs, "puzzle05.txt"))

	tunnels := make(map[int32]*Tunnel)
	for i, letter := range line {
		if t, found := tunnels[letter]; found {
			t.End = i
		} else {
			tunnels[letter] = &Tunnel{
				Start:  i,
				Letter: string(letter),
			}
		}
	}

	visited := make(map[int32]bool)

	current := tunnels[int32(line[0])]
	lastEnd := -2
loop:
	for {
		visited[int32(line[current.Start])] = true

		switch lastEnd {
		case current.Start - 1:
			if current.End == len(line)-1 {
				break loop
			}

			lastEnd = current.End
			next := int32(line[current.End+1])
			current = tunnels[next]
		case current.End - 1:
			lastEnd = current.Start
			next := int32(line[current.Start+1])
			current = tunnels[next]
		default:
			lastEnd = current.End
			next := int32(line[current.End+1])
			current = tunnels[next]
		}
	}

	result := ""
	for _, letter := range line {
		if !visited[letter] && !strings.Contains(result, string(letter)) {
			result += string(letter)
		}
	}

	return result
}

func solvePart3() string {
	line := seq.First(files.Lines(inputs.Inputs, "puzzle05.txt"))

	tunnels := make(map[int32]*Tunnel)
	for i, letter := range line {
		if t, found := tunnels[letter]; found {
			t.End = i
		} else {
			tunnels[letter] = &Tunnel{
				Start:  i,
				Letter: string(letter),
			}
		}
	}

	sum := 0
	current := tunnels[int32(line[0])]
	lastEnd := -2
loop:
	for {
		if current.Letter >= "a" && current.Letter <= "z" {
			sum += current.End - current.Start
		}

		if current.Letter >= "A" && current.Letter <= "Z" {
			sum -= current.End - current.Start
		}

		switch lastEnd {
		case current.Start - 1:
			if current.End == len(line)-1 {
				break loop
			}

			lastEnd = current.End
			next := int32(line[current.End+1])
			current = tunnels[next]
		case current.End - 1:
			lastEnd = current.Start
			next := int32(line[current.Start+1])
			current = tunnels[next]
		default:
			lastEnd = current.End
			next := int32(line[current.End+1])
			current = tunnels[next]
		}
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
