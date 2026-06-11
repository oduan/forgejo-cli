package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/oduan/forgejo-cli/internal/swagger"
)

func main() {
	inputPath := flag.String("input", "", "local Swagger JSON input file")
	outputPath := flag.String("output", "", "generated Go output file")
	flag.Parse()

	if *inputPath == "" || *outputPath == "" {
		fmt.Fprintln(os.Stderr, "both -input and -output are required")
		os.Exit(2)
	}

	input, err := os.Open(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open input: %v\n", err)
		os.Exit(1)
	}
	defer input.Close()

	generated, err := swagger.Generate(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate registry: %v\n", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Dir(*outputPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create output directory: %v\n", err)
		os.Exit(1)
	}
	output, err := os.Create(*outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create output: %v\n", err)
		os.Exit(1)
	}
	defer output.Close()

	if err := swagger.RenderGo(output, generated); err != nil {
		fmt.Fprintf(os.Stderr, "render output: %v\n", err)
		os.Exit(1)
	}
}
