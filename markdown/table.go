package markdown

import (
	"strings"
)

type Table struct {
	Headers []string
	Rows    [][]string
}

// Space saving++
func CreateMarkdownTable(t Table) string {
	var sb strings.Builder

	sb.WriteString("|")
	sb.WriteString(strings.Join(t.Headers, "|"))
	sb.WriteString("\n")

	separators := make([]string, len(t.Headers))
	for i := range separators {
		separators[i] = "-"
	}

	sb.WriteString("|")
	sb.WriteString(strings.Join(separators, "|"))
	sb.WriteString("\n")

	for _, row := range t.Rows {
		sb.WriteString("|")
		sb.WriteString(strings.Join(row, "|"))
		sb.WriteString("\n")
	}

	return sb.String()
}
