package markdown

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Table struct {
	Headers []string
	Rows    [][]string
}

func CreateMarkdownTable(t Table) string {
	if len(t.Headers) == 0 {
		return ""
	}

	escapedHeaders := make([]string, len(t.Headers))
	colWidths := make([]int, len(t.Headers))
	for i, h := range t.Headers {
		escapedHeaders[i] = strings.ReplaceAll(h, "|", "\\|")
		w := utf8.RuneCountInString(escapedHeaders[i])
		if w < 3 {
			w = 3
		}
		colWidths[i] = w
	}

	escapedRows := make([][]string, len(t.Rows))
	for rIdx, row := range t.Rows {
		escapedRow := make([]string, len(t.Headers))
		for cIdx := range t.Headers {
			var cell string
			if cIdx < len(row) {
				cell = strings.ReplaceAll(row[cIdx], "|", "\\|")
			}
			escapedRow[cIdx] = cell
			if w := utf8.RuneCountInString(cell); w > colWidths[cIdx] {
				colWidths[cIdx] = w
			}
		}
		escapedRows[rIdx] = escapedRow
	}

	var sb strings.Builder

	sb.WriteString("|")
	for i, h := range escapedHeaders {
		pad := colWidths[i] - utf8.RuneCountInString(h)
		sb.WriteString(fmt.Sprintf(" %s%s |", h, strings.Repeat(" ", pad)))
	}
	sb.WriteString("\n")

	sb.WriteString("|")
	for _, w := range colWidths {
		sb.WriteString(" " + strings.Repeat("-", w) + " |")
	}
	sb.WriteString("\n")

	for _, row := range escapedRows {
		sb.WriteString("|")
		for i, cell := range row {
			pad := colWidths[i] - utf8.RuneCountInString(cell)
			sb.WriteString(fmt.Sprintf(" %s%s |", cell, strings.Repeat(" ", pad)))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
