package main

import (
	"flag"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Chapter struct {
	FileName      string
	ChapterNumber int
}

func extractChapterNumber(fileName string) int {
	re := regexp.MustCompile(`(?i)(?:chapter|chapters)\s*(\d+)(?:-(\d+))?`)
	matches := re.FindStringSubmatch(fileName)

	if len(matches) > 1 {
		num, err := strconv.Atoi(matches[1])
		if err == nil {
			return num
		}
	}

	re = regexp.MustCompile(`(?i)story so far\s*(\d+)-(\d+)`)
	matches = re.FindStringSubmatch(fileName)

	if len(matches) > 2 {
		num, err := strconv.Atoi(matches[2])
		if err == nil {
			return num
		}
	}

	return 0
}

func main() {
	// Define command-line flags
	inputDir := flag.String("i", "", "Input directory containing PDF files")
	outputFile := flag.String("o", "merged.pdf", "Output PDF file")
	flag.Parse()

	if *inputDir == "" {
		log.Fatal("Input directory is required. Use the -i flag.")
	}

	// Read PDF files from the input directory
	files, err := os.ReadDir(*inputDir)
	if err != nil {
		log.Fatalf("Error reading input directory: %v", err)
	}

	var chapters []Chapter
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(strings.ToLower(file.Name()), ".pdf") {
			chapterNumber := extractChapterNumber(file.Name())
			chapters = append(chapters, Chapter{
				FileName:      filepath.Join(*inputDir, file.Name()),
				ChapterNumber: chapterNumber,
			})
		}
	}

	// Sort chapters by chapter number
	sort.Slice(chapters, func(i, j int) bool {
		return chapters[i].ChapterNumber < chapters[j].ChapterNumber
	})

	var pdfFiles []string
	for _, chapter := range chapters {
		pdfFiles = append(pdfFiles, chapter.FileName)
	}

	if len(pdfFiles) == 0 {
		log.Println("No PDF files found in the input directory.")
		os.Exit(0)
	}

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

	log.Println("Merging PDF files...")
	err = cmd.Run()
	if err != nil {
		log.Fatalf("Error running Ghostscript: %v", err)
	}

	log.Printf("Successfully merged %d PDF files into %s", len(pdfFiles), *outputFile)
}
