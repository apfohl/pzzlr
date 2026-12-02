package files

import (
	"bufio"
	"errors"
	"io"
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
		for lineNumber := 0; scanner.Scan(); lineNumber++ {
			if !yield(lineNumber, scanner.Text()) {
				return
			}
		}

		if err = scanner.Err(); err != nil {
			log.Printf("Failed to read %s: %v", path, err)
		}
	}
}

func Runes(filesystem fs.FS, path string) iter.Seq2[int, rune] {
	return func(yield func(int, rune) bool) {
		file, err := filesystem.Open(path)
		if err != nil {
			log.Printf("Failed to open %s: %v", path, err)
			return
		}
		defer func() {
			if err := file.Close(); err != nil {
				log.Printf("Failed to close %s: %v", path, err)
			}
		}()

		reader := bufio.NewReader(file)

		for position := 0; ; position++ {
			char, _, err := reader.ReadRune()

			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				log.Printf("Failed to read %s: %v", path, err)
				return
			}

			if !yield(position, char) {
				return
			}
		}
	}
}
