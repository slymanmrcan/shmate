package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) View() tea.View {
	rects := m.rects()
	status := m.renderStatusBar(rects)
	view := tea.NewView(status)
	view.AltScreen = true
	if m.mouse && !rects.Narrow {
		view.MouseMode = tea.MouseModeCellMotion
	}
	if m.height <= 1 {
		return view
	}
	if m.focus == FocusPrefix {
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

func (m Model) renderBody(r LayoutRects) string {
	left := m.renderTerminal(r.Term)
	active := func(kind PanelKind) bool {
		return m.focus == FocusPanel && m.activePanel == kind
	}
	if r.Bottom.H > 0 {
		focused := active(m.bottom)
		left = lipgloss.JoinVertical(lipgloss.Left, left, m.theme.RepeatH(r.Term.W, focused),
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
