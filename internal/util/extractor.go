package util

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/ledongthuc/pdf"
	"github.com/unidoc/unioffice/document"
)

func ExtractText(file io.ReadSeeker, fileType string) (string, error) {
	switch fileType {
	case ".pdf":
		return extractPDFText(file)
	case ".docx":
		return extractDOCXText(file)
	default:
		return "", fmt.Errorf("unsupported file type: %s", fileType)
	}
}

func extractPDFText(file io.ReadSeeker) (string, error) {
	// Read entire file into memory
	buf := new(bytes.Buffer)
	size, err := io.Copy(buf, file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Create a bytes reader which implements ReaderAt
	reader := bytes.NewReader(buf.Bytes())

	// Parse PDF
	pdfReader, err := pdf.NewReader(reader, size)
	if err != nil {
		return "", fmt.Errorf("failed to create PDF reader: %w", err)
	}

	var textBuilder strings.Builder
	numPages := pdfReader.NumPage()

	if numPages == 0 {
		return "", fmt.Errorf("PDF has no pages")
	}

	for i := 1; i <= numPages; i++ {
		page := pdfReader.Page(i)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			// Log error but continue with other pages
			continue
		}

		textBuilder.WriteString(text)
		textBuilder.WriteString("\n")
	}

	result := textBuilder.String()
	if strings.TrimSpace(result) == "" {
		return "", fmt.Errorf("no text found in PDF")
	}

	return result, nil
}

func extractDOCXText(file io.ReadSeeker) (string, error) {
	// Read file into buffer
	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, file); err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Create a temporary reader
	reader := bytes.NewReader(buf.Bytes())

	// Open DOCX document
	doc, err := document.Read(reader, int64(buf.Len()))
	if err != nil {
		return "", fmt.Errorf("failed to read DOCX: %w", err)
	}
	defer doc.Close()

	var textBuilder strings.Builder

	// Extract text from paragraphs
	for _, para := range doc.Paragraphs() {
		for _, run := range para.Runs() {
			textBuilder.WriteString(run.Text())
		}
		textBuilder.WriteString("\n")
	}

	// Extract text from tables
	for _, table := range doc.Tables() {
		for _, row := range table.Rows() {
			for _, cell := range row.Cells() {
				for _, para := range cell.Paragraphs() {
					for _, run := range para.Runs() {
						textBuilder.WriteString(run.Text())
						textBuilder.WriteString(" ")
					}
				}
				textBuilder.WriteString("\t")
			}
			textBuilder.WriteString("\n")
		}
	}

	result := textBuilder.String()
	if strings.TrimSpace(result) == "" {
		return "", fmt.Errorf("no text found in DOCX")
	}

	return result, nil
}
