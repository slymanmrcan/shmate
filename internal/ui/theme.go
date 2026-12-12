package ui

import (
	"os"
	"strings"

	"charm.land/lipgloss/v2"
)

// Glyphs holds strictly single-width UI glyphs with an ASCII fallback.
type Glyphs struct {
	VRule      string // Vertical hairline divider
	HRule      string // Horizontal hairline divider
	TeeLeft    string // Vertical-to-horizontal junction
	TeeRight   string // Bottom drawer junction
	Active     string // Active pane marker
	Arrows     string // Horizontal menu navigation
	SelectBar  string // Selected list row left accent bar
	BarFill    string // Compact progress filled cell
	BarEmpty   string // Compact progress empty cell
	DotOn      string // Listening / active dot
	DotOff     string // Idle / loopback dot
	Warn       string // Warning marker
	Err        string // Error marker
	CursorFill string // Focused terminal block cursor
	Ellipsis   string // Truncation marker
	CursorDim  string // Unfocused terminal hollow cursor
}

// Theme defines ANSI-first semantic styles inheriting the user's SSH terminal background.
type Theme struct {
	Glyphs Glyphs

	// Text styles
	Primary   lipgloss.Style
	Muted     lipgloss.Style
	Bold      lipgloss.Style
	Accent    lipgloss.Style
	AccentBld lipgloss.Style
	Info      lipgloss.Style
	OK        lipgloss.Style
	Warn      lipgloss.Style
	Err       lipgloss.Style

	// Interactive / chrome styles
	DividerInactive lipgloss.Style
	DividerActive   lipgloss.Style
	SelectedRow     lipgloss.Style
	StatusBorder    lipgloss.Border
	KeyHint         lipgloss.Style
}

// DefaultTheme builds the 16-color ANSI baseline theme respecting NO_COLOR and locale.
func DefaultTheme() Theme {
	g := detectGlyphs()
	border := lipgloss.NormalBorder()
	if g.VRule == "|" {
		border = lipgloss.ASCIIBorder()
	}

	return Theme{
		Glyphs: g,

		Primary:   lipgloss.NewStyle(),
		Muted:     lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
		Bold:      lipgloss.NewStyle().Bold(true),
		Accent:    lipgloss.NewStyle().Foreground(lipgloss.Color("6")),
		AccentBld: lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true),
		Info:      lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true),
		OK:        lipgloss.NewStyle().Foreground(lipgloss.Color("2")),
		Warn:      lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
		Err:       lipgloss.NewStyle().Foreground(lipgloss.Color("1")),

		DividerInactive: lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
		DividerActive:   lipgloss.NewStyle().Foreground(lipgloss.Color("6")),
		SelectedRow:     lipgloss.NewStyle().Reverse(true).Bold(true),
		StatusBorder:    border,
		KeyHint:         lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true),
	}
}

func detectGlyphs() Glyphs {
	if isUTF8Locale() {
		return Glyphs{
			VRule:      "│",
			HRule:      "─",
			TeeLeft:    "├",
			TeeRight:   "┤",
			Active:     "▸",
			Arrows:     "← →",
			SelectBar:  "▎",
			BarFill:    "▓",
			BarEmpty:   "░",
			DotOn:      "●",
			DotOff:     "○",
			Warn:       "!",
			Err:        "×",
			CursorFill: "▌",
			Ellipsis:   "…",
			CursorDim:  "▯",
		}
	}
	return Glyphs{
		VRule:      "|",
		HRule:      "-",
		TeeLeft:    "+",
		TeeRight:   "+",
		Active:     ">",
		Arrows:     "Left/Right",
		SelectBar:  "|",
		BarFill:    "#",
		BarEmpty:   "-",
		DotOn:      "*",
		DotOff:     "o",
		Warn:       "!",
		Err:        "x",
		CursorFill: "_",
		Ellipsis:   "~",
		CursorDim:  ".",
	}
}

func isUTF8Locale() bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := strings.ToUpper(os.Getenv(k)); v != "" {
			return strings.Contains(v, "UTF-8") || strings.Contains(v, "UTF8")
		}
	}
	return true
}

// RepeatH renders a single horizontal divider line of width w.
func (t Theme) RepeatH(w int, active bool) string {
	if w <= 0 {
		return ""
	}
	line := strings.Repeat(t.Glyphs.HRule, w)
	if active {
		return t.DividerActive.Render(line)
	}
	return t.DividerInactive.Render(line)
}

// RepeatV renders a 1-cell wide vertical divider column of height h.
func (t Theme) RepeatV(h int, active bool) string {
	if h <= 0 {
		return ""
	}
	rows := make([]string, h)
	for i := range rows {
		rows[i] = t.Glyphs.VRule
	}
	col := strings.Join(rows, "\n")
	if active {
		return t.DividerActive.Render(col)
	}
	return t.DividerInactive.Render(col)
}
