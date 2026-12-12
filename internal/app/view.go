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
