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
	quit := m.quitControl(w)
	switch m.focus {
	case FocusHistory, FocusMOTD:
		search := m.truncateLeft(m.historySearch, max(8, w/4)) // leave room for the shortcuts
		label = m.theme.AccentBld.Render(fmt.Sprintf("HISTORY +%d", m.scroll))
		if m.focus == FocusMOTD {
			label = m.theme.AccentBld.Render(fmt.Sprintf("MOTD %d/%d", m.motd.offset+1, len(m.motd.lines)))
			hints = []string{hint("Esc", "Terminal"), hint("j/k", "Line"), hint("PgUp/PgDn", "Page")}
		} else if m.historySearchActive {
			match := ""
			if m.historySearch != "" {
				if len(m.historyMatches) == 0 {
					match = " (0)"
				} else {
					match = fmt.Sprintf(" (%d/%d)", m.historyMatchIdx+1, len(m.historyMatches))
				}
			}
			label = m.theme.AccentBld.Render("/" + search + "_" + match)
			hints = []string{hint("Enter", "Apply"), hint("Esc", "Clear")}
		} else if m.historySearch != "" {
			match := "0"
			if len(m.historyMatches) > 0 {
				match = fmt.Sprintf("%d/%d", m.historyMatchIdx+1, len(m.historyMatches))
			}
			label = m.theme.AccentBld.Render(fmt.Sprintf("HISTORY +%d  /%s (%s)", m.scroll, search, match))
			hints = []string{hint("n/N", "Match"), hint("Esc", "Clear")}
			if !rects.Narrow && m.hasOutputShortcut() {
				hints = append(hints, hint(menu+" c", "Copy"))
			}
		} else {
			hints = []string{hint("Esc", "Terminal"), hint("j/k", "Line"), hint("/", "Search")}
			if !rects.Narrow && m.hasOutputShortcut() {
				hints = append(hints, hint(menu+" c", "Copy"))
			}
		}
		if rects.Narrow {
			hints = []string{quit.text, hint("Esc", "Terminal")}
		}
	case FocusQuitConfirm:
		if !rects.Narrow {
			return m.renderQuitPrompt(w)
		}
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
		if !rects.Narrow && m.canUsePanels() {
			return m.renderPanelMenu(rects, quit)
		}
		label = m.theme.Warn.Render(menu) + "  " + m.theme.Bold.Render("Next key")
		if w >= 48 && !m.readOnly() && m.canUsePanels() {
			hints = append(hints, hint(m.shortcuts["history"], "History"))
			if m.returnFocus == FocusTerm && m.hasOutputShortcut() {
				hints = append(hints, hint("c", "Copy"))
			}
			if m.hasMOTDShortcut() {
				hints = append(hints, hint("m", "MOTD"))
			}
		} else if w >= 48 && !m.readOnly() && m.returnFocus == FocusHistory && m.hasOutputShortcut() {
			hints = append(hints, hint("c", "Copy"))
		}
		if rects.Narrow {
			hints = append(hints, quit.text)
		}
		hints = append(hints, hint("Esc", "Cancel"))
	case FocusPanel:
		kind := m.activePanel
		if w < 90 {
			gap = " "
		}
		label = m.panelTitle(kind).Reverse(true).Render(m.theme.Glyphs.Active + " " + kind.Label())
		back := "Terminal"
		if m.readOnly() {
			back = "Overview"
		} else if kind == PanelFiles && m.browsing != "" {
			back = "Shell dir"
		}
		hints = []string{hint("Esc", back), hint("Tab", "Next pane")}
		if m.rowCount(kind) > 0 {
			hints = append(hints, hint("Up/Down", "Move"))
		}
		if kind != PanelCmds {
			hints = append(hints, hint(m.shortcuts["refresh"], "Refresh"))
		}
		hints = append(hints, hint(m.shortcuts["close"], "Close panel"))
		if m.filterActive && m.filterablePanel(kind) {
			label = m.panelTitle(kind).Reverse(true).Render(m.theme.Glyphs.Active + " FILTER")
			hints = []string{hint("Enter", "Apply"), hint("Esc", "Clear"), hint("Up/Down", "Move")}
		} else if kind == PanelFiles && !m.readOnly() {
			if m.preview != nil {
				hints = []string{hint("Esc", "Files"), hint("j/k", "Scroll"), hint("PgUp/PgDn", "Page"), hint("g/G", "Ends")}
			} else if files := m.visibleFiles(); len(files) > 0 {
				hints = []string{hint("Esc", back)}
				if row := files[m.selectedRow[kind]]; row.openable {
					hints = append(hints, hint("Enter", "Open"))
				} else if row.regular != nil {
					hints = append(hints, hint("Enter", "Preview"))
				}
				hints = append(hints, hint("h", "Up"), hint("/", "Filter"), hint("c", "Copy"), hint("i", "Insert"), hint(".", "Dots"))
			} else if m.directory.path != "" {
				hints = append([]string{hint("Esc", back), hint("h", "Up")}, hints[1:]...)
			}
		} else if kind == PanelFiles && m.readOnly() {
			if len(m.visibleFiles()) > 0 {
				hints = []string{hint("Esc", back), hint("/", "Filter"), hint("c", "Copy"), hint(".", "Dots"), hint("Tab", "Next")}
			}
		} else if kind == PanelPorts && (len(m.visiblePorts()) > 0 || m.panelFilters[PanelPorts] != "") {
			hints = []string{hint("Esc", back), hint("/", "Filter"), hint("c", "Copy"), hint("Tab", "Next"), hint(m.shortcuts["refresh"], "Refresh")}
		} else if kind == PanelDisk && len(m.directory.mounts) > 0 {
			hints = []string{hint("Esc", back), hint("j/k", "Move"), hint("c", "Copy"), hint("Tab", "Next"), hint(m.shortcuts["refresh"], "Refresh")}
		} else if kind == PanelCmds {
			hints = []string{hint("Esc", back), hint("/", "Filter"), hint("c", "Copy"), hint("Tab", "Next"), hint(m.shortcuts["close"], "Close")}
		}
		if m.notice != "" {
			hints = append([]string{m.theme.OK.Bold(true).Render(m.notice)}, hints...)
		}
	default: // FocusTerm
		if !rects.Narrow {
			return m.renderTerminalBar(w, quit)
		}
		label = m.theme.Warn.Render(fmt.Sprintf("narrow  %dx%d min", minCols, minRows))
		hints = []string{quit.text}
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
			label = m.theme.Info.Render("SAFE")
		}
		bar := m.productionBadge() + label + " " + shortcuts
		if m.focus == FocusTerm && lipgloss.Width(bar) > w {
			bar = m.productionBadge() + shortcuts
		}
		return lipgloss.PlaceHorizontal(w, lipgloss.Left, m.truncate(bar, w))
	}

	label = m.productionBadge() + label
	// Preserve space for complete shortcuts before adding a hostname.
	free := w - lipgloss.Width(label) - lipgloss.Width(shortcuts) - 7
	if free >= 10 && m.focus == FocusPanel {
		label += "  " + m.sessionLabel(free-2)
	}
	middle := w - lipgloss.Width(label) - 7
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

func (m Model) renderTerminalBar(w int, quit statusControl) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive.Render
	selectable := !m.readOnly() && !m.capturesMouse()
	help := m.menuLabel() + " then key"
	if m.ctrlDigits && !m.programFocused() {
		help = "Ctrl + number"
		if selectable && m.mouse == nil {
			help += "  " + m.menuLabel() + " to click"
		}
	} else if selectable && m.mouse == nil {
		help += " or click"
	}
	title := "TERM"
	if m.readOnly() {
		title = "SAFE"
	}
	top := line(b.TopLeft+b.Top) + " " + m.productionBadge() + m.theme.SelectedRow.Render(m.theme.Glyphs.Active+" "+title) +
		"  " + m.sessionLabel(20) + "  " + m.theme.Bold.Render(help) + " "
	bottom := line(b.BottomLeft)
	if m.programFocused() {
		bottom += line(b.Bottom) + " " + m.hint(m.menuLabel()+" twice", "to send "+m.menuLabel()+" to the app") + " "
	} else if !m.zen && m.activePanel != 0 {
		focus := m.menuLabel() + " then " + m.focusLabel()
		if m.readOnly() {
			focus = "Tab"
		}
		bottom += line(b.Bottom) + " " + m.hint(focus, "to focus a panel") + " "
		if !selectable {
			bottom += "  " + m.hint("Esc", "to return") + " "
		}
	}
	if selectable {
		bottom += line(b.Bottom) + " " + m.hint("Drag", "to select") + " "
	}
	if !m.programFocused() && m.hasOutputShortcut() {
		bottom += line(b.Bottom) + " " + m.hint(m.menuLabel()+" c", "Copy screen") + " "
	}
	bottom += line(strings.Repeat(b.Bottom, w-lipgloss.Width(bottom)-1) + b.BottomRight)
	return m.statusTop(top, quit) + "\n" + m.renderPanelRow(w) + "\n" + bottom
}

type statusControl struct {
	action, text string
	start, end   int // zero-based columns, end exclusive
}

func (c statusControl) contains(x int) bool { return x >= c.start && x < c.end }

func (m Model) quitControl(w int) statusControl {
	key := m.shortcuts["quit"]
	if m.focus == FocusHistory || m.focus == FocusMOTD || m.focus == FocusTerm && !m.readOnly() {
		key = m.menuLabel() + " " + key
		if m.quickQuitEnabled() {
			key = "Ctrl+Q"
		}
	}
	var text string
	if m.capturesMouse() {
		text = m.theme.Warn.Bold(true).Render("[" + key + " Quit]")
	} else {
		text = m.hint(key, "Quit")
	}
	return statusControl{text: text, start: w - 4 - lipgloss.Width(text), end: w - 4}
}

// Keep Quit in the same corner across the terminal, panel and menu views.
func (m Model) statusTop(left string, quit statusControl) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive.Render
	if m.focus == FocusPrefix {
		line = m.theme.Accent.Render
	}
	left = m.truncate(left, quit.start-1)
	left += line(strings.Repeat(b.Top, quit.start-lipgloss.Width(left)-1))
	return left + " " + quit.text + " " + line(b.Top+b.Top+b.TopRight)
}

func (m Model) confirmControls(w int) (yes, cancel statusControl) {
	yes.text = m.theme.Warn.Bold(true).Render("[Y Quit]")
	cancel.text = m.theme.SelectedRow.Render("[Enter/Esc Cancel]")
	cancel.end = w - 2
	cancel.start = cancel.end - lipgloss.Width(cancel.text)
	yes.end = cancel.start - 3
	yes.start = yes.end - lipgloss.Width(yes.text)
	return yes, cancel
}

func (m Model) renderQuitPrompt(w int) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive.Render
	title := "Quit shmate?"
	top := line(b.TopLeft)
	if !m.readOnly() {
		title = "Quit shmate and close its shell?"
		top += line(b.Top) + " " + m.theme.Warn.Render("Running jobs may stop") + " "
	}
	top += line(strings.Repeat(b.Top, w-lipgloss.Width(top)-1) + b.TopRight)
	yes, cancel := m.confirmControls(w)
	row := line(b.Left) + " " + m.productionBadge() + m.theme.Bold.Render(title)
	row += strings.Repeat(" ", yes.start-lipgloss.Width(row)) + yes.text + "   " + cancel.text + " " + line(b.Right)
	return top + "\n" + row + "\n" + line(b.BottomLeft+strings.Repeat(b.Bottom, w-2)+b.BottomRight)
}

// Both rendering and mouse hit testing use the same cell positions.
func (m Model) panelControls(w int) []statusControl {
	menu := m.focus == FocusPrefix
	direct := !menu && m.ctrlDigits && !m.programFocused()
	visible := m.visiblePanels()
	var items []statusControl
	total := 0
	add := func(action, label string, kind PanelKind) {
		key := m.shortcuts[action]
		if action == "menu" {
			key = m.menuLabel()
		} else if action == "copy" {
			key = "c"
		} else if direct {
			key = strings.TrimPrefix(m.directShortcuts[action], "ctrl+")
		}
		text := label
		if action == "menu" {
			text = m.theme.SelectedRow.Render(key + " " + label)
		} else if menu && kind == m.menuPanel {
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
		items = append(items, statusControl{action: action, text: text, end: width})
		total += width
	}
	if !menu {
		add("menu", "Menu", 0)
	}
	for _, kind := range AllPanels() {
		add(panelNames[kind].action, panelNames[kind].menu, kind)
	}
	if m.zen {
		add("hide", "Restore", 0)
	} else if m.activePanel != 0 {
		add("hide", "Hide", 0)
	}
	add("reset", "Reset", 0)
	if menu && m.returnFocus == FocusTerm && m.hasOutputShortcut() {
		add("copy", "Copy", 0)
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

func (m Model) frameStatus(sections []string, quit statusControl) string {
	b := m.theme.StatusBorder
	line := m.theme.DividerInactive
	rules := make([]string, len(sections))
	for i, section := range sections {
		rules[i] = strings.Repeat(b.Top, lipgloss.Width(section)+2)
	}
	bottom := b.BottomLeft + strings.Join(rules, b.MiddleBottom) + b.BottomRight
	top := line.Render(b.TopLeft + rules[0] + b.MiddleTop)
	row := line.Render(b.Left) + " " + strings.Join(sections, " "+line.Render(b.Left)+" ") + " " + line.Render(b.Right)
	return m.statusTop(top, quit) + "\n" + row + "\n" + line.Render(bottom)
}

// Use the existing three footer rows so opening the menu never resizes the shell.
func (m Model) renderPanelMenu(rects LayoutRects, quit statusControl) string {
	w := rects.Status.W
	b := m.theme.StatusBorder
	line := m.theme.Accent.Render
	action := "Open"
	if m.visiblePanels()[m.menuPanel] {
		action = "Close"
	}
	help := m.hint(m.theme.Glyphs.Arrows, "Select") + "  " + m.hint("Enter", action) + "  " + m.hint("Esc", "Cancel")
	top := line(b.TopLeft+b.Top) + " " + m.productionBadge() + m.theme.Bold.Render(m.menuLabel()+"  Panels") + "  " + help + " "

	row := m.renderPanelRow(w)

	var actions []string
	if !m.zen && m.activePanel != 0 {
		actions = append(actions, m.hint(m.focusLabel(), "Focus"), m.hint(m.shortcuts["refresh"], "Refresh"), m.hint(m.shortcuts["density"], "Density"))
	}
	if !m.readOnly() && m.returnFocus == FocusTerm && (m.shell == nil || !m.shell.screen.IsAltScreen()) {
		actions = append(actions, m.hint(m.shortcuts["history"], "History"))
	}
	if m.returnFocus == FocusTerm && m.hasMOTDShortcut() {
		actions = append(actions, m.hint("m", "MOTD"))
	}
	keys := strings.Join(actions, "  ")
	bottom := line(b.BottomLeft+b.Bottom) + " " + keys + " " + line(strings.Repeat(b.Bottom, w-lipgloss.Width(keys)-5)+b.BottomRight)
	return m.statusTop(top, quit) + "\n" + row + "\n" + bottom
}

func (m Model) hint(key, label string) string {
	return m.theme.KeyHint.Render(key) + " " + label
}
