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

var (
	chapterRegex    = regexp.MustCompile(`(?i)(?:chapter|chapters)\s*(\d+)(?:-(\d+))?`)
	storySoFarRegex = regexp.MustCompile(`(?i)story so far\s*(\d+)-(\d+)`)
	sanitizeRegex   = regexp.MustCompile(`[^a-zA-Z0-9_-]`)
)

type Chapter struct {
	FileName      string
	ChapterNumber int
}

func extractChapterNumber(fileName string) int {
	matches := chapterRegex.FindStringSubmatch(fileName)

	if len(matches) > 1 {
		num, err := strconv.Atoi(matches[1])
		if err == nil {
			return num
		}
	}

	matches = storySoFarRegex.FindStringSubmatch(fileName)

	if len(matches) > 2 {
		num, err := strconv.Atoi(matches[2])
		if err == nil {
			return num
		}
	}

	return 0
}

func sanitizeFileName(name string) string {
	// Replace spaces with underscores
	name = strings.ReplaceAll(name, " ", "_")
	// Remove any invalid characters
	name = sanitizeRegex.ReplaceAllString(name, "")
	return name
}

func findCoverImage(inputDir string) string {
	coverExtensions := []string{".png", ".jpg", ".jpeg"}
	for _, ext := range coverExtensions {
		coverPath := filepath.Join(inputDir, "cover"+ext)
		if _, err := os.Stat(coverPath); err == nil {
			return coverPath
		}
	}
	return ""
}

func main() {
	// Define command-line flags
	inputDir := flag.String("i", "", "Input directory containing PDF files")
	outputDir := flag.String("o", ".", "Output directory for the merged PDF and EPUB files")
	author := flag.String("author", "", "Author of the book")
	bookName := flag.String("book-name", "", "Name of the book")
	flag.Parse()

	if *inputDir == "" {
		log.Fatal("Input directory is required. Use the -i flag.")
	}
	if *author == "" {
		log.Fatal("Author is required. Use the --author flag.")
	}
	if *bookName == "" {
		log.Fatal("Book name is required. Use the --book-name flag.")
	}

	// Create the output directory if it doesn't exist
	if _, err := os.Stat(*outputDir); os.IsNotExist(err) {
		err = os.MkdirAll(*outputDir, 0755)
		if err != nil {
			log.Fatalf("Error creating output directory: %v", err)
		}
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

	sanitizedBookName := sanitizeFileName(*bookName)
	pdfOutputFile := filepath.Join(*outputDir, sanitizedBookName+".pdf")
	epubOutputFile := filepath.Join(*outputDir, sanitizedBookName+".epub")

	// Sort chapters by chapter number
	sort.Slice(chapters, func(i, j int) bool {
		return chapters[i].ChapterNumber < chapters[j].ChapterNumber
	})

	// Print detected chapters and their filenames
	log.Println("Detected chapters in order:")
	for _, chapter := range chapters {
		log.Printf("  Chapter %d: %s", chapter.ChapterNumber, filepath.Base(chapter.FileName))
	}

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
		"-sOutputFile=" + pdfOutputFile,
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

	log.Printf("Successfully merged %d PDF files into %s", len(pdfFiles), pdfOutputFile)

	// Convert the merged PDF to EPUB
	ebookConvertPath := os.Getenv("EBOOK_CONVERT_PATH")
	if ebookConvertPath == "" {
		ebookConvertPath = "/Applications/calibre.app/Contents/MacOS/ebook-convert"
	}

	if _, err := os.Stat(ebookConvertPath); os.IsNotExist(err) {
		log.Fatalf("ebook-convert not found at %s. Please install calibre or set the EBOOK_CONVERT_PATH environment variable.", ebookConvertPath)
	}

	coverImage := findCoverImage(*inputDir)
	ebookConvertArgs := []string{pdfOutputFile, epubOutputFile, "--authors", *author, "--title", *bookName}
	if coverImage != "" {
		ebookConvertArgs = append(ebookConvertArgs, "--cover", coverImage)
		log.Printf("Found cover image: %s", coverImage)
	}

	cmd = exec.Command(ebookConvertPath, ebookConvertArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Println("Converting PDF to EPUB...")
	err = cmd.Run()
	if err != nil {
		log.Fatalf("Error converting to EPUB: %v", err)
	}

	log.Printf("Successfully converted %s to %s", pdfOutputFile, epubOutputFile)

	// Convert EPUB to AZW3
	azw3OutputFile := strings.TrimSuffix(epubOutputFile, filepath.Ext(epubOutputFile)) + ".azw3"
	cmd = exec.Command(ebookConvertPath, epubOutputFile, azw3OutputFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Println("Converting EPUB to AZW3...")
	err = cmd.Run()
	if err != nil {
		log.Fatalf("Error converting to AZW3: %v", err)
	}

	log.Printf("Successfully converted %s to %s", epubOutputFile, azw3OutputFile)
}
