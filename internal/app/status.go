package app

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m Model) menuLabel() string {
	return "Ctrl+" + strings.ToUpper(strings.TrimPrefix(m.shortcuts["menu"], "ctrl+"))
}

func (m Model) focusLabel() string {
	if m.shortcuts["focus"] == "tab" {
		return "Tab"
	}
	return m.shortcuts["focus"]
}

func (m Model) productionBadge() string {
	if m.Mode == ModeProduction {
		return m.theme.Err.Bold(true).Reverse(true).Render("PROD") + " "
	}
	return ""
}

func (m Model) renderStatusBar(rects LayoutRects) string {
	w := rects.Status.W
	var label string
	var hints []string
	gap := "  "
	hint := m.hint
	menu := m.menuLabel()
	quit := hint(menu+" "+m.shortcuts["quit"], "Quit")
	switch m.focus {
	case FocusHistory:
		label = m.theme.AccentBld.Render(fmt.Sprintf("HISTORY +%d", m.scroll))
		hints = []string{hint("Esc", "Terminal"), hint("j/k", "Line"), hint("PgUp/PgDn", "Page")}
		if rects.Narrow {
			hints = []string{quit, hint("Esc", "Terminal")}
		}
	case FocusQuitConfirm:
		label = m.theme.Warn.Render("Quit shmate and close its shell?")
		hints = []string{hint("Y", "Quit"), hint("Enter/Esc", "Cancel")}
		if m.readOnly() || w < 60 {
			label = m.theme.Warn.Render("Quit shmate?")
			hints = []string{hint("Y", "Quit"), hint("Esc", "Cancel")}
		}
		if w < 32 {
			label = m.theme.Warn.Render("Quit?")
			hints = []string{hint("Y", "Yes"), hint("Esc", "No")}
			gap = " "
		}
	case FocusPrefix:
		if !rects.Narrow && m.returnFocus != FocusHistory {
			return m.renderPanelMenu(rects)
		}
		label = m.theme.Warn.Render(menu) + "  " + m.theme.Bold.Render("Next key")
		if w >= 48 && !m.readOnly() && m.returnFocus != FocusHistory {
			hints = append(hints, hint(m.shortcuts["history"], "History"))
		}
		hints = append(hints, hint(m.shortcuts["quit"], "Quit"), hint("Esc", "Cancel"))
	case FocusPanel:
		kind := m.activePanel
		if w < 90 {
			gap = " "
		}
		label = m.panelTitle(kind).Reverse(true).Render(m.theme.Glyphs.Active + " " + kind.Label())
		back := "Terminal"
		if m.readOnly() {
			back = "Overview"
		}
		hints = []string{hint("Esc", back), hint("Tab", "Next pane")}
		if m.rowCount(kind) > 0 {
			hints = append(hints, hint("Up/Down", "Move"))
		}
		if kind != PanelCmds {
			hints = append(hints, hint(m.shortcuts["refresh"], "Refresh"))
		}
		hints = append(hints, hint(m.shortcuts["close"], "Close panel"))
		if kind == PanelFiles && !m.readOnly() {
			if m.preview != nil {
				hints = []string{hint("Esc", "Files"), hint("j/k", "Scroll"), hint("PgUp/PgDn", "Page"), hint("g/G", "Ends")}
			} else if m.rowCount(kind) > 0 && m.directory.files[m.selectedRow[kind]].regular != nil {
				hints = []string{hint("Esc", back), hint("Enter", "Preview"), hint("j/k", "Move"), hint("Tab", "Next"), hint(m.shortcuts["refresh"], "Refresh")}
			}
		}
	default: // FocusTerm
		if !rects.Narrow {
			return m.renderTerminalBar(w, quit)
		}
		label = m.theme.Warn.Render(fmt.Sprintf("narrow  %dx%d min", minCols, minRows))
		hints = []string{quit}
	}

	shortcuts := strings.Join(hints, gap)
	if rects.Status.H == 1 {
		if m.focus == FocusTerm && w < 38 {
			label = m.theme.Warn.Render("narrow")
		}
		if m.focus == FocusPrefix && w < 36 {
			label = m.theme.Warn.Render(menu)
		}
		if m.readOnly() && m.focus == FocusTerm {
			label, shortcuts = m.theme.Info.Render("SAFE"), hint(m.shortcuts["quit"], "Quit")
		}
		return lipgloss.PlaceHorizontal(w, lipgloss.Left, m.truncate(m.productionBadge()+label+" "+shortcuts, w))
	}

	label = m.productionBadge() + label
	// Preserve space for complete shortcuts before adding a hostname.
	free := w - lipgloss.Width(label) - lipgloss.Width(shortcuts) - 7
	if free >= 10 && m.focus == FocusPanel {
		label += "  " + m.sessionLabel(free-2)
	}
	middle := w - lipgloss.Width(label) - 7
	if m.focus == FocusQuitConfirm || m.focus == FocusPrefix {
		quit = ""
	}
	return m.frameStatus([]string{label, lipgloss.PlaceHorizontal(middle, lipgloss.Center, m.truncate(shortcuts, middle))}, quit)
}

func (m Model) sessionLabel(width int) string {
	badge := ""
	if m.ssh {
		badge = m.theme.AccentBld.Render("SSH") + " "
		width -= 4
	}
	return badge + m.theme.Muted.Render(m.truncate(m.host, width))
}

func (m Model) renderTerminalBar(w int, quit string) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive.Render
	help := m.menuLabel() + " then key"
	if m.ctrlDigits {
		help = "Ctrl + number"
	}
	title := "TERM"
	if m.readOnly() {
		title = "SAFE"
	}
	top := line(b.TopLeft+b.Top) + " " + m.productionBadge() + m.theme.SelectedRow.Render(m.theme.Glyphs.Active+" "+title) +
		"  " + m.sessionLabel(20) + "  " + m.theme.Bold.Render(help) + " "
	top += line(strings.Repeat(b.Top, w-lipgloss.Width(top)-lipgloss.Width(quit)-5)) + " " + quit + " " + line(b.Top+b.Top+b.TopRight)
	return top + "\n" + m.renderPanelRow(w) + "\n" + line(b.BottomLeft+strings.Repeat(b.Bottom, w-2)+b.BottomRight)
}

type panelControl struct {
	action, text string
	start, end   int // zero-based columns, end exclusive
}

// Both rendering and mouse hit testing use the same cell positions.
func (m Model) panelControls(w int) []panelControl {
	menu := m.focus == FocusPrefix
	visible := m.visiblePanels()
	var items []panelControl
	total := 0
	add := func(action, label string, kind PanelKind) {
		key := m.shortcuts[action]
		if action == "menu" {
			key = m.menuLabel()
		} else if !menu && m.ctrlDigits {
			key = strings.TrimPrefix(m.directShortcuts[action], "ctrl+")
		}
		text := label
		if menu && kind == m.menuPanel {
			text = m.theme.SelectedRow.Render("[" + key + " " + label + "]")
		} else {
			if visible[kind] {
				text = m.panelTitle(kind).Underline(true).Render(label)
			}
			if key != "" {
				text = m.hint(key, text)
			}
		}
		width := lipgloss.Width(text)
		items = append(items, panelControl{action: action, text: text, end: width})
		total += width
	}
	for _, kind := range AllPanels() {
		add(panelNames[kind].action, panelNames[kind].menu, kind)
	}
	if !menu {
		if m.zen {
			add("hide", "Restore", 0)
		} else if m.activePanel != 0 {
			add("hide", "Hide", 0)
		}
		add("reset", "Reset", 0)
		add("menu", "Menu", 0)
	}
	gap := min(5, (w-4-total)/(len(items)-1))
	x := (w - total - gap*(len(items)-1)) / 2
	for i := range items {
		items[i].start = x
		items[i].end += x
		x = items[i].end + gap
	}
	return items
}

func (m Model) renderPanelRow(w int) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive.Render
	if m.focus == FocusPrefix {
		line = m.theme.Accent.Render
	}
	row := line(b.Left)
	x := 1
	for _, item := range m.panelControls(w) {
		row += strings.Repeat(" ", item.start-x) + item.text
		x = item.end
	}
	return row + strings.Repeat(" ", w-1-x) + line(b.Right)
}

func (m Model) frameStatus(sections []string, quit string) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive
	rules := make([]string, len(sections))
	for i, section := range sections {
		rules[i] = strings.Repeat(b.Top, lipgloss.Width(section)+2)
	}
	bottom := b.BottomLeft + strings.Join(rules, b.MiddleBottom) + b.BottomRight
	// Keep the exit key in the same corner without crowding the panel shortcuts.
	if quit != "" {
		last := len(rules) - 1
		width := max(0, lipgloss.Width(rules[last])-lipgloss.Width(quit)-4)
		rules[last] = strings.Repeat(b.Top, width) + " " + quit + " " + b.Top + b.Top
	}
	top := b.TopLeft + strings.Join(rules, b.MiddleTop) + b.TopRight
	row := line.Render(b.Left) + " " + strings.Join(sections, " "+line.Render(b.Left)+" ") + " " + line.Render(b.Right)
	return line.Render(top) + "\n" + row + "\n" + line.Render(bottom)
}

// Use the existing three footer rows so opening the menu never resizes the shell.
func (m Model) renderPanelMenu(rects LayoutRects) string {
	w := rects.Status.W
	b := m.theme.StatusBorder
	line := m.theme.Accent.Render
	action := "Open"
	if m.visiblePanels()[m.menuPanel] {
		action = "Close"
	}
	help := m.hint(m.theme.Glyphs.Arrows, "Select") + "   " + m.hint("Enter", action) + "   " + m.hint("Esc", "Cancel")
	top := line(b.TopLeft+b.Top) + " " + m.productionBadge() + m.theme.Bold.Render(m.menuLabel()+"  Panels") + " "
	top += line(strings.Repeat(b.Top, w-lipgloss.Width(top)-lipgloss.Width(help)-4)) + " " + help + " " + line(b.Top+b.TopRight)

	row := m.renderPanelRow(w)

	actions := []string{m.hint(m.shortcuts["reset"], "Reset")}
	if m.zen {
		actions = append(actions, m.hint(m.shortcuts["hide"], "Restore"))
	} else if m.activePanel != 0 {
		actions = append(actions, m.hint(m.focusLabel(), "Focus"), m.hint(m.shortcuts["hide"], "Hide"), m.hint(m.shortcuts["refresh"], "Refresh"), m.hint(m.shortcuts["density"], "Density"))
	}
	if !m.readOnly() && m.returnFocus == FocusTerm && (m.shell == nil || !m.shell.screen.IsAltScreen()) {
		actions = append(actions, m.hint(m.shortcuts["history"], "History"))
	}
	actions = append(actions, m.hint(m.shortcuts["quit"], "Quit"))
	keys := strings.Join(actions, "  ")
	bottom := line(b.BottomLeft+b.Bottom) + " " + keys + " " + line(strings.Repeat(b.Bottom, w-lipgloss.Width(keys)-5)+b.BottomRight)
	return top + "\n" + row + "\n" + bottom
}

func (m Model) hint(key, label string) string {
	return m.theme.KeyHint.Render(key) + " " + label
}
