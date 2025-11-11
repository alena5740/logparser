package fileio

import (
	"bufio"
	"logparser/parser"
	"os"
)

type LogEntry struct {
	Text  string
	Level string
}

func ProcessLogFile(filename string) ([]LogEntry, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	scanner := bufio.NewScanner(file)
	var entries []LogEntry

	for scanner.Scan() {
		text := scanner.Text()
		level := parser.DetectLogLevel(text)
		entries = append(entries, LogEntry{Text: text, Level: level})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}
