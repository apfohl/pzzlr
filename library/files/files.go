package files

import (
	"bufio"
	"io/fs"
	"iter"
	"log"
)

func Lines(filesystem fs.FS, path string) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		file, err := filesystem.Open(path)
		if err != nil {
			log.Printf("Failed to open %s: %v", path, err)
			return
		}
		defer func(file fs.File) {
			if closeErr := file.Close(); closeErr != nil {
				log.Printf("Failed to close %s: %v", path, closeErr)
			}
		}(file)

		scanner := bufio.NewScanner(file)
		lineNumber := 0
		for scanner.Scan() {
			lineNumber++
			if !yield(lineNumber, scanner.Text()) {
				return
			}
		}

		if err = scanner.Err(); err != nil {
			log.Printf("Failed to read %s: %v", path, err)
		}
	}
}
