package app

import (
	"fmt"
	"runtime"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m Model) renderStatusBar(rects LayoutRects) string {
	w := rects.Status.W
	var label string
	var hints []string
	hint := m.hint
	switch m.focus {
	case FocusHistory:
		label = m.theme.AccentBld.Render(fmt.Sprintf("HISTORY +%d", m.scroll))
		hints = []string{hint("Esc", "Terminal"), hint("j/k", "Line"), hint("PgUp/PgDn", "Page")}
	case FocusQuitConfirm:
		label = m.theme.Warn.Render("Quit shmate?")
		hints = []string{hint("y", "Quit"), hint("Enter/Esc", "Cancel")}
	case FocusPicker, FocusPrefix:
		if !rects.Narrow {
			return m.renderPanelMenu(rects)
		}
		label = m.theme.Warn.Render("Ctrl+G") + "  " + m.theme.Bold.Render("Next key")
		if w >= 48 {
			hints = append(hints, hint("[", "History"))
		}
		hints = append(hints, hint("q", "Quit"), hint("Esc", "Cancel"))
	case FocusPanel:
		kind, _ := m.currentSplit().Active()
		label = m.theme.AccentBld.Render(m.theme.Glyphs.Active + " " + kind.Label())
		hints = []string{hint("Esc", "Terminal")}
		if rects.Effective == LayoutDual {
			hints = append(hints, hint("Tab", "Switch pane"), hint("[ ]", "Tabs"))
		} else {
			hints = append(hints, hint("Tab", "Next"))
		}
		if m.rowCount(kind) > 0 {
			hints = append(hints, hint("Up/Down", "Move"))
		}
		if kind == PanelFiles || kind == PanelDisk || runtime.GOOS == "linux" && (kind == PanelPorts || kind == PanelSys) {
			hints = append(hints, hint("r", "Refresh"))
		}
		hints = append(hints, hint("+", "Add"), hint("x", "Close"))
	default: // FocusTerm
		label = m.theme.AccentBld.Render(m.theme.Glyphs.Active + " TERM")
		hints = []string{"Press " + hint("Ctrl+G", "for the menu, then")}
		switch {
		case rects.Narrow:
			label = m.theme.Warn.Render(fmt.Sprintf("narrow  %dx%d min", minCols, minRows))
			hints = []string{hint("Ctrl+G", "then") + " " + hint("q", "Quit")}
		case rects.Effective != LayoutPure:
			hints = append(hints, hint("Tab", "Focus panel"), hint("z", "Hide"))
		case m.zen:
			hints = append(hints, hint("z", "Show panels"))
		default:
			hints = append(hints, hint("1", "Files"), hint("q", "Quit"))
		}
	}

	shortcuts := strings.Join(hints, "  ")
	if rects.Status.H == 1 {
		if m.focus == FocusTerm && w < 38 {
			label = m.theme.Warn.Render("narrow")
			shortcuts = hint("Ctrl+G", "then q")
		}
		if m.focus == FocusPrefix && w < 36 {
			label = m.theme.Warn.Render("Ctrl+G")
		}
		return lipgloss.PlaceHorizontal(w, lipgloss.Left, m.truncate(label+"  "+shortcuts, w))
	}

	// Preserve space for complete shortcuts before adding a hostname.
	free := w - lipgloss.Width(label) - lipgloss.Width(shortcuts) - 7
	if free >= 10 && (m.focus == FocusTerm || m.focus == FocusPanel) {
		label += "  " + m.theme.Muted.Render(m.truncate(m.host, free-2))
	}
	middle := w - lipgloss.Width(label) - 7
	return m.frameStatus([]string{label, lipgloss.PlaceHorizontal(middle, lipgloss.Center, m.truncate(shortcuts, middle))})
}

func (m Model) frameStatus(sections []string) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive
	rules := make([]string, len(sections))
	for i, section := range sections {
		rules[i] = strings.Repeat(b.Top, lipgloss.Width(section)+2)
	}
	top := b.TopLeft + strings.Join(rules, b.MiddleTop) + b.TopRight
	row := line.Render(b.Left) + " " + strings.Join(sections, " "+line.Render(b.Left)+" ") + " " + line.Render(b.Right)
	bottom := b.BottomLeft + strings.Join(rules, b.MiddleBottom) + b.BottomRight
	return line.Render(top) + "\n" + row + "\n" + line.Render(bottom)
}

// Use the existing three footer rows so opening the menu never resizes the shell.
func (m Model) renderPanelMenu(rects LayoutRects) string {
	w := rects.Status.W
	b := m.theme.StatusBorder
	line := m.theme.Accent.Render
	title := "Ctrl+G  Panels"
	if m.focus == FocusPicker {
		title = "Add tab"
	}
	help := m.hint(m.theme.Glyphs.Arrows, "Select") + "   " + m.hint("Enter", "Open") + "   " + m.hint("Esc", "Cancel")
	top := line(b.TopLeft+b.Top) + " " + m.theme.Bold.Render(title) + " "
	top += line(strings.Repeat(b.Top, w-lipgloss.Width(top)-lipgloss.Width(help)-4)) + " " + help + " " + line(b.Top+b.TopRight)

	var tabs []string
	for _, kind := range AllPanels() {
		name := panelNames[kind].menu
		key := fmt.Sprint(kind)
		tab := m.hint(key, name)
		if kind == m.menuPanel {
			tab = m.theme.SelectedRow.Render("[" + key + " " + name + "]")
		}
		tabs = append(tabs, tab)
	}
	row := line(b.Left) + lipgloss.PlaceHorizontal(w-2, lipgloss.Center, strings.Join(tabs, "     ")) + line(b.Right)

	if m.focus == FocusPicker {
		return top + "\n" + row + "\n" + line(b.BottomLeft+strings.Repeat(b.Bottom, w-2)+b.BottomRight)
	}
	actions := []string{m.hint("v", "Right"), m.hint("h", "Bottom")}
	if w >= dualMinCols {
		actions = append(actions, m.hint("s", "Split"))
	}
	if rects.Effective != LayoutPure {
		actions = append(actions, m.hint("Tab", "Focus"), m.hint("z", "Hide"), m.hint("x", "Close"), m.hint("d", "Density"))
	} else if m.zen {
		actions = append(actions, m.hint("z", "Restore"))
	}
	if m.returnFocus == FocusTerm && (rects.Effective == LayoutPure || w >= 100) {
		actions = append(actions, m.hint("[", "History"))
	}
	actions = append(actions, m.hint("q", "Quit"))
	keys := strings.Join(actions, "   ")
	bottom := line(b.BottomLeft+b.Bottom) + " " + keys + " " + line(strings.Repeat(b.Bottom, w-lipgloss.Width(keys)-5)+b.BottomRight)
	return top + "\n" + row + "\n" + bottom
}

func (m Model) hint(key, label string) string {
	return m.theme.KeyHint.Render(key) + " " + label
}
