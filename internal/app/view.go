package app

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) View() tea.View {
	rects := m.rects()
	status := m.renderStatusBar(rects)
	view := tea.NewView(status)
	view.AltScreen = true
	if m.height <= 1 {
		return view
	}
	if m.focus == FocusPrefix || m.focus == FocusPicker {
		m.focus = m.returnFocus
	}
	view.Content = lipgloss.JoinVertical(lipgloss.Left, m.renderBody(rects), status)
	if m.shell != nil && m.focus == FocusTerm && !m.shell.screen.CursorHidden() {
		pos := m.shell.screen.CursorPosition()
		style, blink := m.shell.screen.CursorStyle()
		view.Cursor = tea.NewCursor(pos.X, pos.Y)
		view.Cursor.Shape = tea.CursorShape(style)
		view.Cursor.Blink = blink
	}
	return view
}

func (m Model) renderBody(rects LayoutRects) string {
	termView := m.renderTerminal(rects.Term)

	var body string
	switch rects.Effective {
	case LayoutPure:
		body = termView

	case LayoutRight:
		panelActive := m.focus == FocusPanel
		divider := m.theme.RepeatV(rects.Term.H, panelActive)
		splitView := m.renderSplitPane(&m.primary, rects.Primary, panelActive)
		body = lipgloss.JoinHorizontal(lipgloss.Top, termView, divider, splitView)

	case LayoutBottom:
		panelActive := m.focus == FocusPanel
		divider := m.theme.RepeatH(rects.Term.W, panelActive)
		splitView := m.renderSplitPane(&m.primary, rects.Primary, panelActive)
		body = lipgloss.JoinVertical(lipgloss.Left, termView, divider, splitView)

	case LayoutDual:
		topActive := m.focus == FocusPanel && m.activePane == PanePrimary
		botActive := m.focus == FocusPanel && m.activePane == PaneSecondary
		joint := m.theme.DividerInactive.Render(m.theme.Glyphs.TeeLeft)
		vDiv := strings.Join([]string{m.theme.RepeatV(rects.Primary.H, topActive), joint, m.theme.RepeatV(rects.Secondary.H, botActive)}, "\n")
		hDiv := m.theme.RepeatH(rects.Primary.W, false)
		topView := m.renderSplitPane(&m.primary, rects.Primary, topActive)
		botView := m.renderSplitPane(&m.secondary, rects.Secondary, botActive)
		rightCol := lipgloss.JoinVertical(lipgloss.Left, topView, hDiv, botView)
		body = lipgloss.JoinHorizontal(lipgloss.Top, termView, vDiv, rightCol)
	}

	return body
}

func (m Model) renderTerminal(r Rect) string {
	if m.shell == nil {
		return clipBox("", r.W, r.H)
	}
	// Each VT row is already laid out in cells. Pad it without reflowing it.
	content := m.shell.screen.Render()
	if m.scroll > 0 {
		rows := strings.Split(content, "\n")
		history := m.shell.screen.Scrollback()
		n := min(m.scroll, len(rows))
		copy(rows[n:], rows)
		for i := range n {
			line := history.Line(history.Len() - m.scroll + i)
			rows[i] = ansi.Truncate(line.Render(), r.W, "")
		}
		content = strings.Join(rows, "\n")
	}
	return lipgloss.Place(r.W, r.H, lipgloss.Left, lipgloss.Top, content)
}

func (m Model) renderSplitPane(pane *SplitPane, r Rect, focused bool) string {
	if r.W <= 0 || r.H <= 0 {
		return ""
	}
	innerW := max(r.W-2, 1) // Padding(0, 1)

	// Keep the active name and shorten only inactive tabs when space is tight.
	labels := make([]string, len(pane.Tabs))
	for i, kind := range pane.Tabs {
		label := fmt.Sprintf("%d:%s", kind, kind.Label())
		switch {
		case i != pane.ActiveIdx:
			labels[i] = m.theme.Muted.Render(label)
		case focused:
			labels[i] = m.theme.AccentBld.Render(m.theme.Glyphs.Active + " " + label)
		default:
			labels[i] = m.theme.Bold.Render("[" + label + "]")
		}
	}
	tabs := strings.Join(labels, "  ")
	if lipgloss.Width(tabs)+5 > innerW {
		for i, kind := range pane.Tabs {
			if i != pane.ActiveIdx {
				labels[i] = m.theme.Muted.Render(fmt.Sprint(kind))
			}
		}
		tabs = strings.Join(labels, " ")
	}
	activeKind, ok := pane.Active()
	if !ok {
		return clipBox("", r.W, r.H)
	}
	actions := ""
	switch activeKind {
	case PanelPorts:
		actions = "DEMO"
	case PanelFiles, PanelDisk:
		actions = "RO"
		if m.loading {
			actions = "..."
		}
	}
	if focused && lipgloss.Width(tabs)+len(actions)+7 <= innerW {
		actions += "  +  x"
	}
	header := m.justifyLine(tabs, m.theme.Muted.Render(actions), innerW)

	effDensity := ResolveDensity(m.density, r.W)
	if m.density == DensityAuto && (m.layout == LayoutBottom || activeKind == PanelFiles && r.W < 44) {
		effDensity = DensityCompact
	}
	contentLines := m.renderPanelBody(activeKind, effDensity, innerW, max(r.H-1, 0), focused)

	all := make([]string, 0, len(contentLines)+1)
	all = append(all, header)
	all = append(all, contentLines...)

	padded := lipgloss.NewStyle().
		Padding(0, 1).
		Width(r.W).
		Height(r.H).
		MaxWidth(r.W).
		MaxHeight(r.H).
		Render(strings.Join(all, "\n"))
	return padded
}

func (m Model) renderPanelBody(kind PanelKind, d Density, w, h int, focused bool) []string {
	sel := m.selectedRow[kind]
	var rows []string

	if kind == PanelFiles || kind == PanelDisk {
		if m.directory.path == "" {
			if m.loading {
				return []string{m.theme.Muted.Render("Loading...")}
			}
			return []string{m.theme.Warn.Render("Directory unavailable")}
		}
		path := m.directory.path
		badge := ""
		if kind == PanelFiles && m.directory.truncated {
			badge = " 256+"
		}
		available := w - len(badge)
		if lipgloss.Width(path) > available {
			path = m.theme.Glyphs.Ellipsis + ansi.TruncateLeft(path, lipgloss.Width(path)-available+1, "")
		}
		parent, folder := filepath.Split(path)
		rows = append(rows, parent+m.theme.AccentBld.Render(folder)+m.theme.Warn.Render(badge))
	}

	switch kind {
	case PanelFiles:
		files := m.directory.files
		if h >= 9 {
			rows = append(rows, m.theme.RepeatH(w, false))
		}
		if m.directory.unreadable {
			rows = append(rows, m.theme.Warn.Render("Cannot read directory"))
		} else if len(files) == 0 {
			rows = append(rows, m.theme.Muted.Render("Empty directory"))
		}
		count := max(0, h-len(rows))
		first := max(0, sel+1-count)
		for i := first; i < min(first+count, len(files)); i++ {
			rows = append(rows, m.formatFileRow(files[i], d, w, focused && i == sel))
		}

	case PanelSys:
		rows = append(rows,
			m.justifyLine("HOST", m.truncate(m.host, w-6), w),
			m.justifyLine("OS", runtime.GOOS+" / "+runtime.GOARCH, w),
			m.justifyLine("CPU", fmt.Sprintf("%d logical", runtime.NumCPU()), w),
			m.justifyLine("COLORS", m.colorSummary(), w),
		)
		if m.shell != nil && m.shell.cmd != nil {
			rows = append(rows, m.justifyLine("SHELL", displayText(filepath.Base(m.shell.cmd.Path)), w),
				m.justifyLine("PTY", fmt.Sprintf("%d x %d", m.shell.screen.Width(), m.shell.screen.Height()), w),
				m.justifyLine("PID", fmt.Sprint(m.shell.cmd.Process.Pid), w))
		}

	case PanelPorts:
		for i, p := range previewPorts {
			dot := m.theme.Muted.Render(m.theme.Glyphs.DotOff)
			if p.pub {
				dot = m.theme.OK.Render(m.theme.Glyphs.DotOn)
			}
			address, proc := p.proto+" "+p.addr, p.proc
			if d == DensityCompact || lipgloss.Width(address)+3+lipgloss.Width(proc) > w {
				address = p.addr
			}
			if lipgloss.Width(address)+3+lipgloss.Width(proc) > w {
				_, proc, _ = strings.Cut(p.proc, "/")
				_, port, _ := strings.Cut(p.addr, ":")
				address = p.proto + " :" + port
			}
			line := m.justifyLine(dot+" "+address, m.theme.Muted.Render(proc), w)
			if focused && i == sel {
				line = m.theme.SelectedRow.Render(m.justifyLine(m.theme.Glyphs.SelectBar+" "+address, proc, w))
			}
			rows = append(rows, line)
		}

	case PanelDisk:
		info := m.directory
		if info.total == 0 {
			rows = append(rows, m.theme.Warn.Render("Storage unavailable"))
			break
		}
		pct := int(float64(info.used) * 100 / float64(info.total))
		rows = append(rows,
			m.justifyLine(m.bar(pct, pct >= 75), fmt.Sprintf("%d%% used", pct), w),
			m.justifyLine("Used", formatBytes(info.used), w),
			m.justifyLine("Available", formatBytes(info.available), w),
			m.justifyLine("Total", formatBytes(info.total), w),
		)

	case PanelCmds:
		rows = append(rows, m.theme.Muted.Render("REFERENCE ONLY"))
		for i, c := range previewCommands {
			selected := focused && i == sel
			prefix := "  "
			switch {
			case selected && c.risk:
				prefix = m.theme.Glyphs.SelectBar + m.theme.Glyphs.Warn + " "
			case selected:
				prefix = m.theme.Glyphs.SelectBar + " "
			case c.risk:
				prefix = m.theme.Warn.Render(m.theme.Glyphs.Warn) + " "
			}
			line := m.truncate(prefix+c.cmd, w)
			if space := w - lipgloss.Width(line) - 2; d != DensityCompact && space >= 5 {
				desc := m.truncate(c.desc, space)
				if c.risk && space < lipgloss.Width(c.desc) {
					desc = "!RISK"
				}
				if !selected {
					desc = m.theme.Muted.Render(desc)
				}
				line = m.justifyLine(line, desc, w)
			}
			if selected {
				line = m.theme.SelectedRow.Render(line)
			}
			rows = append(rows, line)
		}
	}

	// Keep the reference heading fixed as a short drawer scrolls.
	if len(rows) > h {
		heading := 0
		if kind == PanelCmds {
			heading = 1
		}
		start := max(0, sel+1-(h-heading))
		if start > 0 && h > heading {
			rows = append(rows[:heading], rows[heading+start:]...)
		}
		rows = rows[:h]
	}
	for i, row := range rows {
		rows[i] = m.truncate(row, w)
	}
	return rows
}

// Report the outer terminal's profile. The shell inside the PTY has its own TERM.
func (m Model) colorSummary() string {
	var label string
	switch m.colors {
	case colorprofile.ANSI:
		label = "ANSI 16"
	case colorprofile.ANSI256:
		label = "ANSI 256"
	case colorprofile.TrueColor:
		label = "TrueColor"
	case colorprofile.Unknown:
		return "Detecting..."
	default:
		return "Monochrome"
	}
	dot := m.theme.Glyphs.DotOn
	return m.theme.Info.Render(dot) + m.theme.Accent.Render(dot) + m.theme.OK.Render(dot) +
		m.theme.Warn.Render(dot) + m.theme.Err.Render(dot) + " " + label
}

func (m Model) formatFileRow(f fileRow, d Density, w int, selected bool) string {
	name, size := f.name, f.size
	style := m.theme.Primary
	marker := " "
	if f.dir {
		marker, size, style = m.theme.Glyphs.Active, "DIR", m.theme.Info
	}
	meta := size
	if f.err {
		marker, style = m.theme.Glyphs.Warn, m.theme.Err
	} else {
		switch d {
		case DensityNormal:
			meta = fmt.Sprintf("%4s  %s", meta, f.perm)
		case DensityExpanded:
			meta = fmt.Sprintf("%4s  %s  %s", meta, f.perm, f.owner)
		}
	}
	if lipgloss.Width(meta)+10 > w {
		// Preserve the name when manual density would crowd it out.
		meta = size
	}
	// Keep the directory marker and slash even when a name is clipped.
	if f.dir {
		name = m.truncate(strings.TrimSuffix(name, "/"), max(1, w-lipgloss.Width(meta)-5)) + "/"
	}
	if selected {
		return m.theme.SelectedRow.Render(m.justifyLine(m.theme.Glyphs.SelectBar+marker+" "+name, meta, w))
	}
	return m.justifyLine(style.Render(" "+marker+" "+name), m.theme.Muted.Render(meta), w)
}

func (m Model) bar(pct int, warn bool) string {
	const width = 8
	filled := pct * width / 100
	if filled > width {
		filled = width
	}
	s := strings.Repeat(m.theme.Glyphs.BarFill, filled) + strings.Repeat(m.theme.Glyphs.BarEmpty, width-filled)
	if warn {
		return m.theme.Warn.Render(s)
	}
	return m.theme.Accent.Render(s)
}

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
		label = m.theme.Warn.Render("Quit SMate?")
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
		if kind == PanelFiles || kind == PanelDisk {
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
	for i, name := range []string{"Files", "System", "Ports", "Disk", "Commands"} {
		key := fmt.Sprint(i + 1)
		tab := m.hint(key, name)
		if PanelKind(i+1) == m.menuPanel {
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

func clipBox(s string, w, h int) string {
	return lipgloss.NewStyle().
		Width(w).
		Height(h).
		MaxWidth(w).
		MaxHeight(h).
		Render(s)
}

func (m Model) justifyLine(left, right string, width int) string {
	rw := lipgloss.Width(right)
	if rw >= width {
		return m.truncate(right, width)
	}
	left = m.truncate(left, width-rw-1)
	return left + strings.Repeat(" ", width-rw-lipgloss.Width(left)) + right
}

func (m Model) truncate(s string, width int) string {
	return ansi.Truncate(s, width, m.theme.Glyphs.Ellipsis)
}
