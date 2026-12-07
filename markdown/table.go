package markdown

import (
	"strings"

	"src.elv.sh/pkg/md"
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

	return md.RenderString(sb.String(), &md.FmtCodec{})
}
