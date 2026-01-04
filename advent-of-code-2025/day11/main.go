package main

import (
	"fmt"
	"strings"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/task"
)

func parseDevices() map[string][]string {
	type device struct {
		Name    string
		Outputs []string
	}

	dvcs := seq.Map(
		files.Lines(inputs.Inputs, "day11.txt"),
		func(index int, value string) (int, device) {
			parts := strings.Split(value, ": ")
			return index, device{parts[0], strings.Split(parts[1], " ")}
		},
	)

	devices := make(map[string][]string)
	for _, devs := range dvcs {
		devices[devs.Name] = devs.Outputs
	}

	return devices
}

func dfs(devices map[string][]string, memo map[string]uint64, current string, end string) uint64 {
	if cached, found := memo[current]; found {
		return cached
	}

	if current == end {
		return 1
	}

	total := uint64(0)
	for _, output := range devices[current] {
		total += dfs(devices, memo, output, end)
	}

	memo[current] = total

	return total
}

func solvePart1() string {
	devices := parseDevices()

	count := dfs(devices, make(map[string]uint64), "you", "out")

	return fmt.Sprintf("%d", count)
}

func solvePart2() string {
	devices := parseDevices()

	svrDac := dfs(devices, make(map[string]uint64), "svr", "dac")
	dacFft := dfs(devices, make(map[string]uint64), "dac", "fft")
	fftOut := dfs(devices, make(map[string]uint64), "fft", "out")

	product := svrDac * dacFft * fftOut

	svrFft := dfs(devices, make(map[string]uint64), "svr", "fft")
	fftDac := dfs(devices, make(map[string]uint64), "fft", "dac")
	dacOut := dfs(devices, make(map[string]uint64), "dac", "out")

	product += svrFft * fftDac * dacOut

	return fmt.Sprintf("%d", product)
}

func main() {
	fmt.Print(task.Run(task.Parts{
		solvePart1,
		solvePart2,
	}))
}
