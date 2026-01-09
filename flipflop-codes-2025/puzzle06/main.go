package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/apfohl/pzzlr/flipflop-codes-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

type BirdSpeed struct {
	X int
	Y int
}

func getBirdSpeeds() []BirdSpeed {
	birdSpeeds := make([]BirdSpeed, 0)
	for _, line := range files.Lines(inputs.Inputs, "puzzle06.txt") {
		parts := strings.Split(line, ",")

		birdSpeed := BirdSpeed{}
		birdSpeed.X, _ = strconv.Atoi(parts[0])
		birdSpeed.Y, _ = strconv.Atoi(parts[1])

		birdSpeeds = append(birdSpeeds, birdSpeed)
	}

	return birdSpeeds
}

func solvePart1() string {
	sum := 0
	sky := int64(1000)
	time := int64(100)

	for _, speed := range getBirdSpeeds() {
		x := ((int64(speed.X)*time)%sky + sky) % sky
		y := ((int64(speed.Y)*time)%sky + sky) % sky

		if x >= 250 && x <= 749 && y >= 250 && y <= 749 {
			sum += 1
		}
	}

	return fmt.Sprintf("%d", sum)
}

func takePhotos(birdSpeeds []BirdSpeed, seconds int64) int {
	sum := 0
	sky := int64(1000)

	for year := int64(1); year <= 1000; year++ {
		time := year * seconds
		for _, speed := range birdSpeeds {
			x := ((int64(speed.X)*time)%sky + sky) % sky
			y := ((int64(speed.Y)*time)%sky + sky) % sky

			if x >= 250 && x <= 749 && y >= 250 && y <= 749 {
				sum += 1
			}
		}
	}

	return sum
}

func solvePart2() string {
	return fmt.Sprintf("%d", takePhotos(getBirdSpeeds(), int64(3600)))
}

func solvePart3() string {
	return fmt.Sprintf("%d", takePhotos(getBirdSpeeds(), int64(31556926)))
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		solvePart3,
	}))
}
