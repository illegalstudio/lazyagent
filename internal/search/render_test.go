package search

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// bracketHighlights marks highlighted text with brackets, which tests can see
// without a color terminal.
func bracketHighlights(t *testing.T) {
	old := styleHighlight
	styleHighlight = lipgloss.NewStyle().Transform(func(s string) string { return "[" + s + "]" })
	t.Cleanup(func() { styleHighlight = old })
}

func TestHighlightWhenLowercaseIsLonger(t *testing.T) {
	bracketHighlights(t)
	for _, tc := range []struct{ text, query, want string }{
		{"ȺȺ parser", "parser", "ȺȺ [parser]"},
		{"Ⱥrena", "ⱥrena", "[Ⱥrena]"},
	} {
		if got := highlight(tc.text, searchTerms(tc.query)); got != tc.want {
			t.Errorf("highlight(%q, %q) = %q, want %q", tc.text, tc.query, got, tc.want)
		}
	}
}

func TestHighlightWhenLowercaseIsShorter(t *testing.T) {
	bracketHighlights(t)
	for _, tc := range []struct{ text, query, want string }{
		{"İİ", "parser", "İİ"},
		{"İstanbul parser", "parser", "İstanbul [parser]"},
		{"\u212Aelvin scale", "kelvin", "[\u212Aelvin] scale"}, // U+212A KELVIN SIGN
	} {
		if got := highlight(tc.text, searchTerms(tc.query)); got != tc.want {
			t.Errorf("highlight(%q, %q) = %q, want %q", tc.text, tc.query, got, tc.want)
		}
	}
}
