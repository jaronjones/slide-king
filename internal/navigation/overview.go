package navigation

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	overviewSelected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E8B4BC"))
	overviewNormal   = lipgloss.NewStyle().Faint(true)
	overviewTitle    = lipgloss.NewStyle().Bold(true).Padding(0, 0, 1, 2)
)

// Overview represents the table of contents overlay state.
type Overview struct {
	Active bool
	Cursor int
}

// NewOverview creates a new Overview.
func NewOverview() Overview {
	return Overview{}
}

// Begin activates the overview and sets the cursor to the current page.
func (o *Overview) Begin(currentPage int) {
	o.Active = true
	o.Cursor = currentPage
}

// Done deactivates the overview.
func (o *Overview) Done() {
	o.Active = false
}

// MoveUp moves the cursor up, clamping at 0.
func (o *Overview) MoveUp() {
	if o.Cursor > 0 {
		o.Cursor--
	}
}

// MoveDown moves the cursor down, clamping at max-1.
func (o *Overview) MoveDown(max int) {
	if o.Cursor < max-1 {
		o.Cursor++
	}
}

// GoToFirst moves the cursor to the first slide.
func (o *Overview) GoToFirst() {
	o.Cursor = 0
}

// GoToLast moves the cursor to the last slide.
func (o *Overview) GoToLast(max int) {
	o.Cursor = max - 1
}

// ExtractTitle returns the first # heading from a slide, or the first non-empty
// line as a fallback. Returns "Untitled" for empty slides.
func ExtractTitle(slide string) string {
	var firstNonEmpty string
	for _, line := range strings.Split(slide, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimPrefix(trimmed, "# ")
		}
		if firstNonEmpty == "" {
			firstNonEmpty = trimmed
		}
	}
	if firstNonEmpty != "" {
		return firstNonEmpty
	}
	return "Untitled"
}

// Render renders the overview as a scrollable list of slide titles.
func (o *Overview) Render(slides []string, width, height int) string {
	// Reserve space for the title header and padding
	availableLines := height - 4
	if availableLines < 1 {
		availableLines = 1
	}

	total := len(slides)

	// Calculate the visible window centered on the cursor
	start := 0
	end := total
	if total > availableLines {
		start = o.Cursor - availableLines/2
		if start < 0 {
			start = 0
		}
		end = start + availableLines
		if end > total {
			end = total
			start = end - availableLines
		}
	}

	var b strings.Builder
	b.WriteString(overviewTitle.Render("Table of Contents"))
	b.WriteString("\n")

	for i := start; i < end; i++ {
		title := ExtractTitle(slides[i])
		line := fmt.Sprintf("  %2d. %s", i+1, title)
		if i == o.Cursor {
			b.WriteString(overviewSelected.Render("> "+line))
		} else {
			b.WriteString(overviewNormal.Render("  "+line))
		}
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}
