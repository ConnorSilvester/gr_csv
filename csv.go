// Package gr_csv provides a simplified API for reading csv files.
//
// It offers a higher-level interface for common read operations,
// such as parsing and finding titles
package gr_csv

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

var lazyQuotes bool

// CSVFile represents an in-memory csv file, consisting of the headers and the row data.
type CSVFile struct {
	Titles []string
	Rows   []CSVRow
}

// CSVRow represents a single row of data in the file.
type CSVRow struct {
	Fields []string
}

const (
	bom = "\uFEFF"
)

// ParseFile, parses a file into a CSVFile type given a filepath.
// Returns nil and error if the file doesn't exist.
func ParseFile(filePath string) (*CSVFile, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	csvFile, err := ParseReader(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filePath, err)
	}
	return csvFile, nil
}

// ParseReader, parses a io.Reader into a CSVFile.
// Returns nil and error if the file doesn't exist.
func ParseReader(r io.Reader) (*CSVFile, error) {
	r = stripBOM(r)
	r, err := normalizeLineEndings(r)
	if err != nil {
		return nil, err
	}

	reader := csv.NewReader(r)
	reader.FieldsPerRecord = 0
	reader.TrimLeadingSpace = false
	reader.LazyQuotes = lazyQuotes

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("csv parse: %w", err)
	}

	csvFile := &CSVFile{}

	if len(records) == 0 {
		return csvFile, nil
	}

	csvFile.Titles = records[0]
	csvFile.Rows = make([]CSVRow, 0, len(records)-1)
	for _, rec := range records[1:] {
		csvFile.Rows = append(csvFile.Rows, CSVRow{Fields: rec})
	}

	return csvFile, nil
}

// FindTitleIndex finds the first index of the given title inside the CSVFile headers.
// Matching is case-insensitive.
// Returns the index or -1 if not found.
func (csv *CSVFile) FindTitleIndex(title string) int {
	for i, s := range csv.Titles {
		if strings.EqualFold(s, title) {
			return i
		}
	}
	return -1
}

// FindTitleIndexes finds all the indexes of the given title inside the CSVFile headers.
// Matching is case-insensitive.
// Returns a list of indexes or an empty list if not found.
func (csv *CSVFile) FindTitleIndexes(title string) []int {
	var result []int
	for i, s := range csv.Titles {
		if strings.EqualFold(s, title) {
			result = append(result, i)
		}
	}
	return result
}

// FindTitleIndexContains finds the first index of a title that contains the given string
// Matching is case-insensitive.
// Returns the index or -1 if not found.
func (csv *CSVFile) FindTitleIndexContains(substr string) int {
	substr = strings.ToLower(substr)
	for i, s := range csv.Titles {
		if strings.Contains(strings.ToLower(s), substr) {
			return i
		}
	}
	return -1
}

// FindTitleIndexesContains finds all indexes of titles that contain the given string
// Matching is case-insensitive.
// Returns a list of indexes or an empty list if not found.
func (csv *CSVFile) FindTitleIndexesContains(substr string) []int {
	substr = strings.ToLower(substr)
	var result []int
	for i, s := range csv.Titles {
		if strings.Contains(strings.ToLower(s), substr) {
			result = append(result, i)
		}
	}
	return result
}

// GetRow safely gets a row
// Returns the row at the given index or an empty row if nothing is found.
func (csv *CSVFile) GetRow(index int) CSVRow {
	if index < 0 || index >= len(csv.Rows) {
		return CSVRow{}
	}
	return csv.Rows[index]
}

// GetField safely gets a field
// Returns the string at the given index or an empty string if nothing is found.
func (row *CSVRow) GetField(index int) string {
	if index < 0 || index >= len(row.Fields) {
		return ""
	}
	return row.Fields[index]
}

// LookupRow safely gets a row
// Returns the row at the given index or an empty row if nothing is found.
// Also returns true or false if found
func (csv *CSVFile) LookupRow(index int) (CSVRow, bool) {
	if index < 0 || index >= len(csv.Rows) {
		return CSVRow{}, false
	}
	return csv.Rows[index], true
}

// LookupField safely gets a field
// Returns the string at the given index or an empty string if nothing is found.
// Also returns true or false if found
func (row *CSVRow) LookupField(index int) (string, bool) {
	if index < 0 || index >= len(row.Fields) {
		return "", false
	}
	return row.Fields[index], true
}

// FieldAt safely gets a field at a given row and field index
// Returns the string at the given indexes or an empty string if nothing is found.
func (csv *CSVFile) FieldAt(rowIndex, fieldIndex int) string {
	v, _ := csv.LookupFieldAt(rowIndex, fieldIndex)
	return v
}

// LookupFieldAt safely gets a field at a given row and field index
// Returns the string at the given indexes or an empty string if nothing is found.
// Also returns true or false if found
func (csv *CSVFile) LookupFieldAt(rowIndex, fieldIndex int) (string, bool) {
	row, ok := csv.LookupRow(rowIndex)
	if !ok {
		return "", false
	}
	return row.LookupField(fieldIndex)
}

// LookupTitleAt safely gets a title at a given index
// Returns the title or "" if out of range.
// Also returns true or false if found
func (csv *CSVFile) LookupTitleAt(index int) (string, bool) {
	if index < 0 || index >= len(csv.Titles) {
		return "", false
	}
	return csv.Titles[index], true
}

// TitleAt returns the title at index, or "" if out of range.
func (csv *CSVFile) TitleAt(index int) string {
	t, _ := csv.LookupTitleAt(index)
	return t
}

// RowCount, returns the number of rows in the csv file, excluding the header row.
func (csv *CSVFile) RowCount() int {
	return len(csv.Rows)
}

// stripBOM returns a reader that skips a leading UTF-8 BOM if one is present.
// It peeks the first three bytes and only consumes them if they match.
// non-BOM input is untouched.
func stripBOM(r io.Reader) io.Reader {
	br := bufio.NewReader(r)
	peek, err := br.Peek(3)
	if err == nil && string(peek) == bom {
		_, _ = br.Discard(3)
	}
	return br
}

// normalizeLineEndings returns a reader that replaces all \r\n with \n
// Needed to normalize the data
func normalizeLineEndings(r io.Reader) (io.Reader, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.NewReader(s), nil
}

func AllowLazyQuotes(value bool) {
	lazyQuotes = value
}
