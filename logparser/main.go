package main

import (
	"flag"
	"fmt"
	"logparser/colors"
	"logparser/fileio"
	"os"
	"strings"
)

func main() {
	levelFilter := flag.String("level", "", "фильтр по уровню логов")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("Укажи файл с логами")
		os.Exit(1)
	}

	filename := flag.Arg(0)
	entries, err := fileio.ProcessLogFile(filename)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	for i, entry := range entries {
		if *levelFilter == "" || strings.EqualFold(entry.Level, *levelFilter) {
			colored := colors.Colorize(entry.Level)
			fmt.Printf("%3d [%s] %s\n", i+1, colored, entry.Text)
		}
	}
}
