package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	switch m.focus {
	case FocusHistory:
		if key == m.shortcuts["menu"] {
			m.openMenu()
			return nil
		}
		page := max(1, m.rects().Term.H-1)
		switch key {
		case "k", "up":
			m.scroll++
		case "j", "down":
			m.scroll--
		case "pgup", "b":
			m.scroll += page
		case "pgdown", "space":
			m.scroll -= page
		case "esc", "q", "ctrl+c":
			m.scroll = 0
		}
		m.scroll = min(m.scroll, m.shell.screen.ScrollbackLen())
		if m.scroll <= 0 {
			m.scroll, m.focus = 0, FocusTerm
		}
	case FocusQuitConfirm:
		if !msg.IsRepeat && (key == "y" || key == "Y") {
			return tea.Quit
		}
		m.focus = m.returnFocus
	case FocusPrefix:
		return m.handlePrefixKey(msg)
	case FocusTerm, FocusPanel:
		switch {
		case key == m.shortcuts["menu"]:
			m.openMenu()
		case m.focus == FocusPanel:
			if key == m.shortcuts["refresh"] {
				return m.refreshPanels(panelSet{})
			}
			if key == m.shortcuts["quit"] {
				return m.requestQuit()
			}
			m.handlePanelKey(key)
		case m.shell != nil:
			m.shell.sendKey(msg)
			if msg.Code == tea.KeyEnter && !m.shell.screen.IsAltScreen() {
				if visible := m.visiblePanels(); visible[PanelFiles] || visible[PanelDisk] {
					// Allow the shell to finish a directory change first.
					return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return refreshDirectoryMsg{} })
				}
			}
		}
	}
	return nil
}

func (m *Model) openMenu() {
	m.returnFocus, m.focus = m.focus, FocusPrefix
	m.menuPanel = m.activePanel
	if m.menuPanel == 0 {
		m.menuPanel = PanelFiles
	}
}

func (m *Model) requestQuit() tea.Cmd {
	if !m.confirmQuit {
		return tea.Quit
	}
	m.returnFocus, m.focus = m.focus, FocusQuitConfirm
	return nil
}

func (m Model) panelShortcut(key string) (PanelKind, bool) {
	for _, kind := range AllPanels() {
		if key == m.shortcuts[panelNames[kind].action] {
			return kind, true
		}
	}
	return 0, false
}

func (m *Model) handlePrefixKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	m.focus = m.returnFocus
	switch {
	case key == m.shortcuts["quit"]:
		return m.requestQuit()
	case m.focus == FocusHistory:
		return nil
	case key == m.shortcuts["refresh"]:
		return m.refreshPanels(panelSet{})
	case key == m.shortcuts["menu"] && m.shell != nil:
		m.shell.sendKey(msg)
		return nil
	case key == m.shortcuts["history"] && m.focus == FocusTerm && m.shell != nil && !m.shell.screen.IsAltScreen():
		m.scroll = min(m.shell.screen.ScrollbackLen(), max(1, m.rects().Term.H-1))
		if m.scroll > 0 {
			m.focus = FocusHistory
		}
		return nil
	case m.rects().Narrow:
		return nil
	}
	if kind, ok := m.panelShortcut(key); ok {
		m.togglePanel(kind)
		return nil
	}
	switch key {
	case "left", "up":
		m.focus = FocusPrefix
		m.menuPanel--
		if m.menuPanel < PanelFiles {
			m.menuPanel = PanelCmds
		}
	case "right", "down":
		m.focus = FocusPrefix
		m.menuPanel++
		if m.menuPanel > PanelCmds {
			m.menuPanel = PanelFiles
		}
	case "enter":
		m.togglePanel(m.menuPanel)
	case m.shortcuts["right"], m.shortcuts["bottom"], m.shortcuts["stacked"], m.shortcuts["reset"]:
		m.setLayout(key)
	case m.shortcuts["hide"]:
		m.toggleZen()
	case m.shortcuts["close"]:
		if !m.zen && m.activePanel != 0 {
			m.closePanel(m.activePanel)
		}
	case m.shortcuts["density"]:
		m.density = (m.density + 1) % 4
	case m.shortcuts["focus"]:
		m.toggleFocus()
	}
	return nil
}

func (m *Model) handlePanelKey(key string) {
	if kind, ok := m.panelShortcut(key); ok {
		m.openPanel(kind)
		return
	}
	switch key {
	case "esc", "ctrl+c":
		m.focus = FocusTerm
	case m.shortcuts["close"]:
		m.closePanel(m.activePanel)
	case "tab":
		m.nextPanel(1)
	case "shift+tab":
		m.nextPanel(-1)
	case "j", "down", "k", "up", "g", "G":
		kind := m.activePanel
		last := m.rowCount(kind) - 1
		if last < 0 {
			return
		}
		switch key {
		case "j", "down":
			m.selectedRow[kind] = min(m.selectedRow[kind]+1, last)
		case "k", "up":
			m.selectedRow[kind] = max(m.selectedRow[kind]-1, 0)
		case "g":
			m.selectedRow[kind] = 0
		case "G":
			m.selectedRow[kind] = last
		}
	}
}
