package task

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/apfohl/pzzlr/library/ipc"
)

func Run(parts Parts) string {
	output := ipc.TaskOutput{
		Parts: []ipc.PartResult{},
	}

	for i, part := range parts {
		start := time.Now()

		result := part()

		duration := time.Since(start).Microseconds()

		output.Parts = append(output.Parts, ipc.PartResult{
			Name:     fmt.Sprintf("Part %d", i+1),
			Solution: result,
			Duration: duration,
		})
	}

	jsonOutput, err := json.Marshal(output)
	if err != nil {
		log.Fatalf("Error marshaling JSON: %v\n", err)
	}

	return string(jsonOutput)
}
