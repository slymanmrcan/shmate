package app

// Files and System share the right column. The drawer has a single owner,
// so closing it cannot reveal an older panel underneath.
type panelLayout struct {
	filesOpen, systemOpen bool
	bottom                PanelKind // zero when the drawer is closed
}

func (m *Model) openPanel(kind PanelKind) {
	m.zen = false
	switch kind {
	case PanelFiles:
		m.filesOpen = true
	case PanelSys:
		m.systemOpen = true
	case PanelPorts, PanelDisk, PanelCmds:
		m.bottom = kind
	}
	m.activePanel = kind
}

func (m *Model) closePanel(kind PanelKind) {
	switch kind {
	case PanelFiles:
		m.filesOpen = false
	case PanelSys:
		m.systemOpen = false
	case m.bottom:
		m.bottom = 0
	}
	if kind == m.activePanel {
		m.nextPanel(1)
	}
}

func (m *Model) nextPanel(step int) {
	visible := m.visiblePanels()
	kind := m.activePanel
	for range PanelCmds {
		kind += PanelKind(step)
		if kind > PanelCmds {
			kind = PanelFiles
		} else if kind < PanelFiles {
			kind = PanelCmds
		}
		// A separate drawer cycles through tabs instead of leaving its split.
		if m.panelOnly && m.bottom != 0 && kind >= PanelPorts {
			m.openPanel(kind)
			return
		}
		if visible[kind] {
			m.activePanel = kind
			return
		}
	}
	m.activePanel = 0
	m.focus = FocusTerm
}

func (m *Model) toggleFocus() {
	if m.focus == FocusPanel {
		m.focus = FocusTerm
	} else if m.visiblePanels()[m.activePanel] {
		m.focus = FocusPanel
	}
}

func (m *Model) toggleZen() {
	if m.filesOpen || m.systemOpen || m.bottom != 0 {
		m.zen = !m.zen
	}
	m.focus = FocusTerm
}

func (m *Model) togglePanel(kind PanelKind) {
	if m.visiblePanels()[kind] {
		m.closePanel(kind)
	} else {
		m.openPanel(kind)
	}
}

// The original right, bottom and stacked layouts remain available as presets.
func (m *Model) setLayout(key string) {
	m.zen = false
	m.activePanel = PanelFiles
	switch key {
	case m.shortcuts["right"]:
		m.filesOpen, m.systemOpen, m.bottom = true, false, 0
	case m.shortcuts["stacked"]:
		m.filesOpen, m.systemOpen, m.bottom = true, true, 0
	case m.shortcuts["bottom"]:
		m.filesOpen, m.systemOpen = false, false
		if m.bottom == 0 {
			m.bottom = PanelPorts
		}
		m.activePanel = m.bottom
	case m.shortcuts["reset"]:
		m.panelLayout = m.startup
		m.activePanel = 0
		m.nextPanel(1)
	}
}
