package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	// Define command-line flags
	inputDir := flag.String("i", "", "Input directory containing PDF files")
	outputFile := flag.String("o", "merged.pdf", "Output PDF file")
	flag.Parse()

	if *inputDir == "" {
		fmt.Println("Input directory is required. Use the -i flag.")
		os.Exit(1)
	}

	// Read PDF files from the input directory
	files, err := os.ReadDir(*inputDir)
	if err != nil {
		fmt.Printf("Error reading input directory: %v", err)
		os.Exit(1)
	}

	var pdfFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(strings.ToLower(file.Name()), ".pdf") {
			pdfFiles = append(pdfFiles, filepath.Join(*inputDir, file.Name()))
		}
	}

	if len(pdfFiles) == 0 {
		fmt.Println("No PDF files found in the input directory.")
		os.Exit(0)
	}

	// Sort the PDF files alphabetically
	sort.Strings(pdfFiles)

	// Construct the Ghostscript command
	gsArgs := []string{
		"-sDEVICE=pdfwrite",
		"-dCompatibilityLevel=1.4",
		"-dPDFSETTINGS=/ebook",
		"-dNOPAUSE",
		"-dQUIET",
		"-dBATCH",
		"-sOutputFile=" + *outputFile,
	}
	gsArgs = append(gsArgs, pdfFiles...)

	cmd := exec.Command("gs", gsArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("Merging PDF files...")
	err = cmd.Run()
	if err != nil {
		fmt.Printf("Error running Ghostscript: %v", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully merged %d PDF files into %s", len(pdfFiles), *outputFile)
}
