# Stormweaver

Stormweaver is a command-line tool written in Go to merge weekly PDF book chapters and convert them into a single EPUB file, perfect for organizing in a Calibre library.

## Description

This tool automates the process of combining multiple PDF files, each representing a weekly chapter of a book, into one cohesive document. It then converts this merged document into the EPUB format, which is ideal for e-readers and digital library management systems like Calibre.

## Features

*   Merge multiple PDF files in a specified order.
*   Convert the merged PDF to EPUB format.
*   Simple and easy-to-use command-line interface.

## Installation

(Instructions to be added once the project is further developed)

```
go get github.com/your-username/stormweaver
```

## Usage

(Instructions to be added once the project is further developed)

```sh
go run main.go -i <input_directory> -o <output_directory> --author "Author Name" --book-name "Book Name"
```

## Dependencies

*   Go
*   (Potentially a Go library for PDF manipulation, like `unidoc` or similar)
*   (Potentially a command-line tool like `pandoc` for EPUB conversion if not using a native Go library)

## Contributing

Contributions are welcome! Please feel free to submit a pull request.
