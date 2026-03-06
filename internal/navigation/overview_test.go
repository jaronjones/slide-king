package navigation

import "testing"

func TestExtractTitle(t *testing.T) {
	tests := []struct {
		name     string
		slide    string
		expected string
	}{
		{"heading", "# Hello World", "Hello World"},
		{"heading with leading whitespace", "  # Hello World", "Hello World"},
		{"heading after blank lines", "\n\n# Hello World\nsome content", "Hello World"},
		{"no heading fallback", "Some text\nmore text", "Some text"},
		{"empty slide", "", "Untitled"},
		{"whitespace only", "   \n  \n  ", "Untitled"},
		{"h2 fallback to first non-empty", "## Subtitle\nsome text", "## Subtitle"},
		{"heading preferred over earlier text", "preamble\n# Actual Title", "Actual Title"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractTitle(tt.slide)
			if got != tt.expected {
				t.Errorf("ExtractTitle() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestOverviewNavigation(t *testing.T) {
	o := NewOverview()

	// Initially inactive
	if o.Active {
		t.Error("expected overview to be inactive initially")
	}

	// Begin sets active and cursor
	o.Begin(3)
	if !o.Active {
		t.Error("expected overview to be active after Begin")
	}
	if o.Cursor != 3 {
		t.Errorf("expected cursor at 3, got %d", o.Cursor)
	}

	// MoveDown clamps at max-1
	o.MoveDown(5)
	if o.Cursor != 4 {
		t.Errorf("expected cursor at 4, got %d", o.Cursor)
	}
	o.MoveDown(5)
	if o.Cursor != 4 {
		t.Errorf("expected cursor clamped at 4, got %d", o.Cursor)
	}

	// MoveUp clamps at 0
	o.Cursor = 0
	o.MoveUp()
	if o.Cursor != 0 {
		t.Errorf("expected cursor clamped at 0, got %d", o.Cursor)
	}

	// GoToFirst / GoToLast
	o.Cursor = 3
	o.GoToFirst()
	if o.Cursor != 0 {
		t.Errorf("expected cursor at 0, got %d", o.Cursor)
	}
	o.GoToLast(10)
	if o.Cursor != 9 {
		t.Errorf("expected cursor at 9, got %d", o.Cursor)
	}

	// Done deactivates
	o.Done()
	if o.Active {
		t.Error("expected overview to be inactive after Done")
	}
}
