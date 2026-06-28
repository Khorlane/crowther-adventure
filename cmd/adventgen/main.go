package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Khorlane/crowther-adventure/internal/adventdata"
)

func main() {
	input := flag.String("input", "original/advdat.77-03-11", "preserved Adventure data file")
	output := flag.String("output", "internal/generated", "generated Go output directory")
	flag.Parse()

	if err := run(*input, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(input, output string) error {
	file, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("open source data: %w", err)
	}
	defer file.Close()

	doc, err := adventdata.Parse(file)
	if err != nil {
		return err
	}
	files, err := adventdata.Generate(doc, filepath.Base(input))
	if err != nil {
		return err
	}
	return adventdata.WriteGeneratedFiles(output, files)
}
