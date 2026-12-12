package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if (m.focus == FocusPrefix || m.focus == FocusPicker) && !m.rects().Narrow {
		switch key {
		case "left", "up":
			m.menuPanel--
			if m.menuPanel < PanelFiles {
				m.menuPanel = PanelCmds
			}
			return nil
		case "right", "down":
			m.menuPanel++
			if m.menuPanel > PanelCmds {
				m.menuPanel = PanelFiles
			}
			return nil
		case "enter":
			m.focus = m.returnFocus
			m.openTabInActiveSplit(m.menuPanel)
			return nil
		}
	}
	switch m.focus {
	case FocusHistory:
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
		if key == "y" || key == "Y" {
			return tea.Quit
		}
		m.focus = m.returnFocus
	case FocusPicker:
		if key == "esc" || key == "ctrl+c" {
			m.focus = m.returnFocus
		} else if kind, ok := panelShortcut(key); ok {
			m.focus = m.returnFocus
			m.openTabInActiveSplit(kind)
		}
	case FocusPrefix:
		// Consume the prefix even when a command leaves the destination unchanged.
		m.focus = m.returnFocus
		if key == "r" {
			return m.refreshPanels(panelSet{})
		}
		if key == "ctrl+g" && m.shell != nil {
			m.shell.screen.SendText("\x07")
		} else {
			m.handlePrefixKey(key)
		}
	case FocusTerm, FocusPanel:
		switch {
		case key == "ctrl+g":
			m.openMenu(FocusPrefix)
		case m.focus == FocusPanel:
			if key == "r" {
				return m.refreshPanels(panelSet{})
			}
			if key == "q" || key == "ctrl+c" {
				m.returnFocus, m.focus = FocusPanel, FocusQuitConfirm
			} else {
				m.handlePanelKey(key)
			}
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

func (m *Model) openMenu(focus FocusMode) {
	m.returnFocus, m.focus = m.focus, focus
	m.menuPanel = PanelFiles
	if kind, ok := m.currentSplit().Active(); ok {
		m.menuPanel = kind
	}
}

func panelShortcut(key string) (PanelKind, bool) {
	if len(key) == 1 {
		kind := PanelKind(key[0]) - '0'
		if kind >= PanelFiles && kind <= PanelCmds {
			return kind, true
		}
	}
	return 0, false
}

func (m *Model) handlePrefixKey(key string) {
	if key == "q" {
		m.focus = FocusQuitConfirm
		return
	}
	rects := m.rects()
	if key == "[" && m.focus == FocusTerm && m.shell != nil && !m.shell.screen.IsAltScreen() {
		m.scroll = min(m.shell.screen.ScrollbackLen(), max(1, rects.Term.H-1))
		if m.scroll > 0 {
			m.focus = FocusHistory
		}
		return
	}
	if rects.Narrow {
		return
	}
	if kind, ok := panelShortcut(key); ok {
		m.openTabInActiveSplit(kind)
		return
	}
	switch key {
	case "+", "a":
		m.openMenu(FocusPicker)
	case "v":
		m.setSplitLayout(LayoutRight)
	case "h":
		m.setSplitLayout(LayoutBottom)
	case "s":
		m.toggleDualSplit()
	case "z":
		m.toggleZen()
	case "x":
		if rects.Effective != LayoutPure {
			m.closeActiveTab()
		}
	case "d":
		m.density = (m.density + 1) % 4
	case "tab":
		if m.focus == FocusPanel {
			m.focus = FocusTerm
		} else if rects.Effective != LayoutPure {
			m.focus = FocusPanel
		}
	}
}

func (m *Model) handlePanelKey(key string) {
	pane := m.currentSplit()
	if kind, ok := panelShortcut(key); ok {
		pane.OpenOrFocus(kind)
		return
	}
	switch key {
	case "esc":
		m.focus = FocusTerm
	case "+", "a":
		m.openMenu(FocusPicker)
	case "x":
		m.closeActiveTab()
	case "tab":
		if m.rects().Effective != LayoutDual {
			pane.NextTab()
		} else if m.activePane == PanePrimary {
			m.activePane = PaneSecondary
		} else {
			m.activePane = PanePrimary
		}
	case "shift+tab", "[":
		pane.PrevTab()
	case "]":
		pane.NextTab()
	case "j", "down", "k", "up", "g", "G":
		kind, _ := pane.Active()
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
