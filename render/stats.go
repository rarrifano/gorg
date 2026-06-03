package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/fatih/color"
	"github.com/rarrifano/gorg/query"
)

var (
	colorBar     = color.New(color.FgGreen)
	colorBarEmpty = color.New(color.FgHiBlack)
	colorPercent = color.New(color.FgWhite, color.Bold)
	colorLabel   = color.New(color.FgHiBlack)
)

const barWidth = 20

// ProjectStatsBar writes a single-line project progress summary to w.
func ProjectStatsBar(w io.Writer, stats query.ProjectStats) {
	filled := 0
	if stats.Total > 0 {
		filled = (stats.Done * barWidth) / stats.Total
	}

	fmt.Fprintf(w, "  ")
	colorPercent.Fprintf(w, "%-20s", stats.Slug)
	fmt.Fprintf(w, "  ")
	colorBar.Fprint(w, strings.Repeat("█", filled))
	colorBarEmpty.Fprint(w, strings.Repeat("░", barWidth-filled))
	fmt.Fprintf(w, "  ")
	colorPercent.Fprintf(w, "%3d%%", stats.Percent())
	fmt.Fprintf(w, "  ")

	parts := []string{}
	if stats.Now > 0 {
		parts = append(parts, fmt.Sprintf("%d now", stats.Now))
	}
	if stats.Todo > 0 {
		parts = append(parts, fmt.Sprintf("%d todo", stats.Todo))
	}
	if stats.Wait > 0 {
		parts = append(parts, fmt.Sprintf("%d wait", stats.Wait))
	}
	parts = append(parts, fmt.Sprintf("%d done", stats.Done))

	colorLabel.Fprint(w, strings.Join(parts, "  "))
	fmt.Fprintln(w)
}
