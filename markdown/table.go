package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type Table struct {
	Headers []string
	Rows    [][]string
}

func CreateMarkdownTable(t Table) string {
	var sb strings.Builder

	sb.WriteString("| " + strings.Join(t.Headers, " | ") + " |\n")

	separators := make([]string, len(t.Headers))
	for i := range separators {
		separators[i] = "---"
	}
	sb.WriteString("| " + strings.Join(separators, " | ") + " |\n")

	for _, row := range t.Rows {
		escapedRow := make([]string, len(row))
		for i, cell := range row {
			escapedRow[i] = strings.ReplaceAll(cell, "|", "\\|")
		}
		sb.WriteString("| " + strings.Join(escapedRow, " | ") + " |\n")
	}

	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
		),
	)

	var buf bytes.Buffer

	if err := md.Convert([]byte(sb.String()), &buf); err != nil {
		return ""
	}

	return buf.String()
}
