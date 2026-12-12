package app

// PanelKind identifies one of the 5 read-only auxiliary panels.
type PanelKind int

const (
	PanelFiles PanelKind = iota + 1
	PanelSys
	PanelPorts
	PanelDisk
	PanelCmds
)

// Label returns the short uppercase tab title.
func (p PanelKind) Label() string {
	switch p {
	case PanelFiles:
		return "FILES"
	case PanelSys:
		return "SYS"
	case PanelPorts:
		return "PORTS"
	case PanelDisk:
		return "DISK"
	case PanelCmds:
		return "CMDS"
	default:
		return "PANEL"
	}
}

// AllPanels returns panels in numeric shortcut order (1..5).
func AllPanels() []PanelKind {
	return []PanelKind{PanelFiles, PanelSys, PanelPorts, PanelDisk, PanelCmds}
}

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
