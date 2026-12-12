package app

// SplitPane holds dynamically opened panel tabs inside a single split region.
// When Tabs is empty, the split is hidden and consumes zero viewport cells.
type SplitPane struct {
	Tabs      []PanelKind
	ActiveIdx int
}

// IsEmpty reports whether no tabs are currently open in this split.
func (s *SplitPane) IsEmpty() bool {
	return len(s.Tabs) == 0
}

// Active returns the currently selected panel tab and ok=true, or ok=false if empty.
func (s *SplitPane) Active() (PanelKind, bool) {
	if len(s.Tabs) == 0 {
		return 0, false
	}
	if s.ActiveIdx < 0 || s.ActiveIdx >= len(s.Tabs) {
		s.ActiveIdx = 0
	}
	return s.Tabs[s.ActiveIdx], true
}

// OpenOrFocus focuses the tab if already open, or appends it dynamically as a new tab.
func (s *SplitPane) OpenOrFocus(kind PanelKind) {
	for i, t := range s.Tabs {
		if t == kind {
			s.ActiveIdx = i
			return
		}
	}
	s.Tabs = append(s.Tabs, kind)
	s.ActiveIdx = len(s.Tabs) - 1
}

// CloseActive removes the active tab and adjusts ActiveIdx.
// Returns true if the split is now completely empty (ready to collapse).
func (s *SplitPane) CloseActive() bool {
	if len(s.Tabs) == 0 {
		return true
	}
	s.Tabs = append(s.Tabs[:s.ActiveIdx], s.Tabs[s.ActiveIdx+1:]...)
	if len(s.Tabs) == 0 {
		s.ActiveIdx = 0
		return true
	}
	if s.ActiveIdx >= len(s.Tabs) {
		s.ActiveIdx = len(s.Tabs) - 1
	}
	return false
}

// NextTab cycles forward through dynamically opened tabs.
func (s *SplitPane) NextTab() {
	if len(s.Tabs) <= 1 {
		return
	}
	s.ActiveIdx = (s.ActiveIdx + 1) % len(s.Tabs)
}

// PrevTab cycles backward through dynamically opened tabs.
func (s *SplitPane) PrevTab() {
	if len(s.Tabs) <= 1 {
		return
	}
	s.ActiveIdx = (s.ActiveIdx - 1 + len(s.Tabs)) % len(s.Tabs)
}

func (m *Model) currentSplit() *SplitPane {
	if m.activePane == PaneSecondary && m.rects().Effective == LayoutDual {
		return &m.secondary
	}
	return &m.primary
}

func (m *Model) openTabInActiveSplit(kind PanelKind) {
	m.zen = false
	if m.layout == LayoutPure {
		if m.prevLayout == LayoutPure {
			m.prevLayout = LayoutRight
		}
		m.layout = m.prevLayout
	}
	pane := m.currentSplit()
	pane.OpenOrFocus(kind)
}

func (m *Model) setSplitLayout(mode LayoutMode) {
	m.zen = false
	if m.primary.IsEmpty() {
		m.primary.OpenOrFocus(PanelFiles)
	}
	m.layout = mode
	m.prevLayout = mode
	m.activePane = PanePrimary
}

func (m *Model) toggleDualSplit() {
	if m.layout == LayoutDual || m.width < dualMinCols {
		m.setSplitLayout(LayoutRight)
		return
	}
	m.zen = false
	if m.primary.IsEmpty() {
		m.primary.OpenOrFocus(PanelFiles)
	}
	if m.secondary.IsEmpty() {
		// Pick a sensible complementary second pane.
		second := PanelSys
		if active, ok := m.primary.Active(); ok && active == PanelSys {
			second = PanelFiles
		}
		m.secondary.OpenOrFocus(second)
	}
	m.layout = LayoutDual
	m.prevLayout = LayoutDual
	m.activePane = PaneSecondary
}

func (m *Model) toggleZen() {
	if m.zen || m.layout == LayoutPure {
		if !m.primary.IsEmpty() {
			m.zen = false
			if m.prevLayout == LayoutPure {
				m.prevLayout = LayoutRight
			}
			m.layout = m.prevLayout
		}
		m.focus = FocusTerm
		return
	}
	m.prevLayout = m.layout
	m.zen = true
	m.focus = FocusTerm
}

func (m *Model) closeActiveTab() {
	if m.layout == LayoutDual && m.activePane == PaneSecondary {
		if m.secondary.CloseActive() {
			m.layout = LayoutRight
			m.prevLayout = LayoutRight
			m.activePane = PanePrimary
		}
		return
	}

	if m.primary.CloseActive() {
		if m.layout == LayoutDual && !m.secondary.IsEmpty() {
			// Promote secondary split into primary cleanly.
			m.primary = m.secondary
			m.secondary = SplitPane{}
			m.layout = LayoutRight
			m.prevLayout = LayoutRight
			m.activePane = PanePrimary
			return
		}
		m.layout = LayoutPure
		m.zen = false
		m.focus = FocusTerm
	}
}
