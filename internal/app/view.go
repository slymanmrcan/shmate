package app

import (
	"fmt"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) View() tea.View {
	if m.focus == FocusOutput {
		// Show only the frozen visible terminal rows on the alternate screen so
		// Select All and mouse drags exclude panels and outer scrollback.
		view := tea.NewView(m.outputText)
		view.AltScreen = true
		return view
	}
	rects := m.rects()
	view := tea.NewView("")
	view.AltScreen = true
	if m.capturesMouse() {
		view.MouseMode = tea.MouseModeCellMotion
	}
	if m.panelOnly {
		view.Content = m.renderPanelView(rects)
		return view
	}
	view.Content = m.renderStatusBar(rects)
	if m.height <= 1 {
		return view
	}
	view.Content = lipgloss.JoinVertical(lipgloss.Left, m.renderBody(rects), view.Content)
	if m.shell != nil && m.bodyFocus() == FocusTerm && !m.shell.screen.CursorHidden() {
		pos := m.shell.screen.CursorPosition()
		style, blink := m.shell.screen.CursorStyle()
		view.Cursor = tea.NewCursor(pos.X, pos.Y)
		view.Cursor.Shape = tea.CursorShape(style)
		view.Cursor.Blink = blink
	}
	return view
}

func (m Model) renderPanelView(r LayoutRects) string {
	if m.focus == FocusQuitConfirm {
		return m.truncate(m.theme.Warn.Render("Close split? [y/N]"), m.width)
	}
	if m.width < 16 || m.height < 2 {
		return clipBox(m.truncate(m.activePanel.Label(), m.width), max(1, m.width), max(1, m.height))
	}
	if m.bottom != 0 {
		return m.renderSplitPane(m.bottom, r.Bottom, true)
	}
	return m.renderSplitPane(PanelFiles, r.Files, m.activePanel == PanelFiles) + "\n" +
		m.renderSplitPane(PanelSys, r.System, m.activePanel == PanelSys)
}

func (m Model) renderBody(r LayoutRects) string {
	left := m.renderTerminal(r.Term)
	active := func(kind PanelKind) bool {
		return m.bodyFocus() == FocusPanel && m.activePanel == kind
	}
	if r.Bottom.H > 0 {
		focused := active(m.bottom)
		left = lipgloss.JoinVertical(lipgloss.Left, left, m.drawerDivider(r, focused),
			m.renderSplitPane(m.bottom, r.Bottom, focused))
	}

	if r.Files.H == 0 && r.System.H == 0 {
		return left
	}
	var right, divider []string
	if r.Files.H > 0 {
		right = append(right, m.renderSplitPane(PanelFiles, r.Files, active(PanelFiles)))
		divider = append(divider, m.theme.RepeatV(r.Files.H, active(PanelFiles)))
	}
	if r.Files.H > 0 && r.System.H > 0 {
		right = append(right, m.theme.RepeatH(r.Files.W, active(PanelSys) || active(PanelFiles)))
		divider = append(divider, m.theme.DividerInactive.Render(m.theme.Glyphs.TeeLeft))
	}
	if r.System.H > 0 {
		right = append(right, m.renderSplitPane(PanelSys, r.System, active(PanelSys)))
		divider = append(divider, m.theme.RepeatV(r.System.H, active(PanelSys)))
	}
	rule := strings.Join(divider, "\n")
	if r.Bottom.H > 0 {
		lines := strings.Split(rule, "\n")
		lines[r.Term.H] = m.theme.DividerInactive.Render(m.theme.Glyphs.TeeRight)
		rule = strings.Join(lines, "\n")
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, left, rule, strings.Join(right, "\n"))
}

// Reuse the divider cell row and the open panels' snapshots. Closing a
// data source also removes its readings, without changing the PTY size.
func (m Model) drawerDivider(r LayoutRects, focused bool) string {
	w := r.Bottom.W
	var meters []string
	add := func(name string, pct int) {
		bar, style := m.usageBar(pct)
		value := m.theme.Muted.Render("  --")
		if pct >= 0 {
			value = style.Bold(true).Render(fmt.Sprintf("%3d%%", pct))
		}
		if w >= 68 {
			value = bar + " " + value
		}
		meters = append(meters, m.theme.Bold.Render(name)+" "+value)
	}
	if r.System.W > 0 {
		add("CPU", m.system.cpu)
		add("RAM", m.system.ram)
	}
	if r.Files.W > 0 || m.bottom == PanelDisk {
		add("DISK", m.directory.usedPercent())
	}
	if len(meters) == 0 {
		return m.theme.RepeatH(w, focused)
	}
	strip := " " + strings.Join(meters, " "+m.theme.RepeatH(2, focused)+" ") + " "
	space := w - lipgloss.Width(strip)
	return m.theme.RepeatH(space/2, focused) + strip + m.theme.RepeatH(space-space/2, focused)
}

func (m Model) renderTerminal(r Rect) string {
	if m.readOnly() {
		return m.renderOverview(r)
	}
	if m.shell == nil {
		return clipBox("", r.W, r.H)
	}
	if m.bodyFocus() == FocusMOTD || m.focus == FocusQuitConfirm && m.returnFocus == FocusMOTD {
		start := m.motd.offset
		end := min(start+r.H, len(m.motd.lines))
		return clipBox(strings.Join(m.motd.lines[start:end], "\n"), r.W, r.H)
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
	if m.historySearch != "" {
		rows := strings.Split(content, "\n")
		top := m.shell.screen.ScrollbackLen() - m.scroll
		needle := strings.ToLower(m.historySearch)
		for i := range rows {
			line := m.shell.line(top + i)
			if cells := matchingCells(line, needle); len(cells) > 0 {
				current := m.historyMatchIdx >= 0 && m.historyMatches[m.historyMatchIdx] == top+i
				rows[i] = ansi.Truncate(highlightCells(line, cells, current).Render(), r.W, "")
			}
		}
		content = strings.Join(rows, "\n")
	}
	return lipgloss.Place(r.W, r.H, lipgloss.Left, lipgloss.Top, content)
}

// The overview uses only the snapshots already requested by visible panels.
func (m Model) renderOverview(r Rect) string {
	title := m.theme.OK.Bold(true).Render("SAFE MODE")
	if r.W < 42 || r.H < 10 {
		return clipBox(title+"\nRead-only. No shell.\n80x24 for panels", r.W, r.H)
	}
	w := min(66, r.W-4)
	lines := []string{
		m.justifyLine(title, m.theme.Bold.Render(m.truncate(m.host, w-12)), w),
		m.theme.Muted.Render("Read-only. No shell or command input."),
		m.theme.RepeatH(w, false),
	}
	field := func(name, value string) {
		lines = append(lines, m.justifyLine(m.theme.Label.Render(name), m.truncate(value, w-12), w))
	}
	field("Platform", runtime.GOOS+" / "+runtime.GOARCH)
	visible := m.visiblePanels()
	if visible[PanelFiles] || visible[PanelDisk] {
		if m.directory.path != "" {
			field("Directory", m.directory.path)
		}
		if d := m.directory; d.total > 0 {
			field("Disk free", formatBytes(d.available)+" / "+formatBytes(d.total))
			lines = append(lines, m.diskUsage(d.usedPercent(), w))
		}
	}
	if visible[PanelPorts] && (!m.portsLoading || len(m.ports.rows) > 0) && !m.ports.unavailable {
		count := fmt.Sprint(len(m.ports.rows))
		if m.ports.partial {
			count += " (partial)"
		}
		field("Port rows", count)
	}
	if m.rects().Narrow {
		lines = append(lines, m.theme.Warn.Render("Resize to 80x24 to show panels."))
	}
	help := m.hint(m.shortcuts["refresh"], "Refresh")
	if visible[m.activePanel] {
		help += "   " + m.hint("Tab", "Focus panel")
	}
	help += "   " + m.hint(m.shortcuts["quit"], "Quit")
	lines = append(lines, m.theme.RepeatH(w, false), help)
	return lipgloss.Place(r.W, r.H, lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n"))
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

// Keep the end of paths and typed text, where the differences are.
func (m Model) truncateLeft(s string, width int) string {
	if over := lipgloss.Width(s) - width; over > 0 {
		return m.theme.Glyphs.Ellipsis + ansi.TruncateLeft(s, over+lipgloss.Width(m.theme.Glyphs.Ellipsis), "")
	}
	return s
}

func (m Model) truncate(s string, width int) string {
	return ansi.Truncate(s, width, m.theme.Glyphs.Ellipsis)
}
