package app

import (
	"fmt"
	"runtime"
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
		if w < 60 {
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
		if w >= 48 && m.returnFocus != FocusHistory {
			hints = append(hints, hint(m.shortcuts["history"], "History"))
		}
		hints = append(hints, hint(m.shortcuts["quit"], "Quit"), hint("Esc", "Cancel"))
	case FocusPanel:
		kind := m.activePanel
		if w < 90 {
			gap = " "
		}
		label = m.theme.AccentBld.Render(m.theme.Glyphs.Active + " " + kind.Label())
		hints = []string{hint("Esc", "Terminal"), hint("Tab", "Next pane")}
		if m.rowCount(kind) > 0 {
			hints = append(hints, hint("Up/Down", "Move"))
		}
		if kind == PanelFiles || kind == PanelDisk || runtime.GOOS == "linux" && (kind == PanelPorts || kind == PanelSys) {
			hints = append(hints, hint(m.shortcuts["refresh"], "Refresh"))
		}
		hints = append(hints, hint(m.shortcuts["close"], "Close panel"))
	default: // FocusTerm
		label = m.theme.AccentBld.Render(m.theme.Glyphs.Active + " TERM")
		if rects.Narrow {
			label = m.theme.Warn.Render(fmt.Sprintf("narrow  %dx%d min", minCols, minRows))
			hints = []string{quit}
		} else {
			var panels []string
			for _, kind := range AllPanels() {
				panels = append(panels, m.shortcuts[panelNames[kind].action])
			}
			panelKeys := strings.Join(panels, "/")
			if panelKeys == "1/2/3/4/5" {
				panelKeys = "1-5"
			} else if w < 90 {
				gap = " "
			}
			hints = []string{hint(menu, "Menu"), hint(menu+" "+panelKeys, "Panels")}
			switch {
			case m.zen:
				hints = append(hints, hint(menu+" "+m.shortcuts["hide"], "Restore"))
			case m.activePanel == 0:
				hints = append(hints, hint(menu+" "+m.shortcuts["reset"], "Reset"))
			default:
				hints = append(hints, hint(menu+" "+m.focusLabel(), "Focus"), hint(menu+" "+m.shortcuts["hide"], "Hide"))
			}
		}
	}

	shortcuts := strings.Join(hints, gap)
	if rects.Status.H == 1 {
		if m.focus == FocusTerm && w < 38 {
			label = m.theme.Warn.Render("narrow")
		}
		if m.focus == FocusPrefix && w < 36 {
			label = m.theme.Warn.Render(menu)
		}
		return lipgloss.PlaceHorizontal(w, lipgloss.Left, m.truncate(label+" "+shortcuts, w))
	}

	// Preserve space for complete shortcuts before adding a hostname.
	free := w - lipgloss.Width(label) - lipgloss.Width(shortcuts) - 7
	if free >= 10 && (m.focus == FocusTerm || m.focus == FocusPanel) {
		label += "  " + m.theme.Muted.Render(m.truncate(m.host, free-2))
	}
	middle := w - lipgloss.Width(label) - 7
	if m.focus == FocusQuitConfirm || m.focus == FocusPrefix {
		quit = ""
	}
	return m.frameStatus([]string{label, lipgloss.PlaceHorizontal(middle, lipgloss.Center, m.truncate(shortcuts, middle))}, quit)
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
	top := line(b.TopLeft+b.Top) + " " + m.theme.Bold.Render(m.menuLabel()+"  Panels") + " "
	top += line(strings.Repeat(b.Top, w-lipgloss.Width(top)-lipgloss.Width(help)-4)) + " " + help + " " + line(b.Top+b.TopRight)

	var items []string
	for _, kind := range AllPanels() {
		name := panelNames[kind].menu
		key := m.shortcuts[panelNames[kind].action]
		item := m.hint(key, name)
		if kind == m.menuPanel {
			item = m.theme.SelectedRow.Render("[" + key + " " + name + "]")
		}
		items = append(items, item)
	}
	row := line(b.Left) + lipgloss.PlaceHorizontal(w-2, lipgloss.Center, strings.Join(items, "     ")) + line(b.Right)

	actions := []string{m.hint(m.shortcuts["reset"], "Reset")}
	if m.zen {
		actions = append(actions, m.hint(m.shortcuts["hide"], "Restore"))
	} else if m.activePanel != 0 {
		actions = append(actions, m.hint(m.focusLabel(), "Focus"), m.hint(m.shortcuts["hide"], "Hide"), m.hint(m.shortcuts["refresh"], "Refresh"), m.hint(m.shortcuts["density"], "Density"))
	}
	if m.returnFocus == FocusTerm && (m.shell == nil || !m.shell.screen.IsAltScreen()) {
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
