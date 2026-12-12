package app

import (
	"os"
	"runtime"

	tea "charm.land/bubbletea/v2"
)

// PanelKind identifies one of the 5 read-only auxiliary panels.
type PanelKind int

const (
	PanelFiles PanelKind = iota + 1
	PanelSys
	PanelPorts
	PanelDisk
	PanelCmds
)

var panelNames = [...]struct{ tab, menu string }{
	PanelFiles: {"FILES", "Files"},
	PanelSys:   {"SYS", "System"},
	PanelPorts: {"PORTS", "Ports"},
	PanelDisk:  {"DISK", "Disk"},
	PanelCmds:  {"CMDS", "Commands"},
}

// Label returns the short uppercase tab title.
func (p PanelKind) Label() string {
	if p < PanelFiles || p > PanelCmds {
		return "PANEL"
	}
	return panelNames[p].tab
}

// AllPanels returns panels in numeric shortcut order (1..5).
func AllPanels() []PanelKind {
	return []PanelKind{PanelFiles, PanelSys, PanelPorts, PanelDisk, PanelCmds}
}

type panelSet [len(panelNames)]bool

func (m Model) visiblePanels() (visible panelSet) {
	layout := m.rects().Effective
	if layout == LayoutPure {
		return visible
	}
	if kind, ok := m.primary.Active(); ok {
		visible[kind] = true
	}
	if kind, ok := m.secondary.Active(); layout == LayoutDual && ok {
		visible[kind] = true
	}
	return visible
}

// Read newly visible panels once. Explicit refresh passes an empty previous set.
// Each query runs independently so a slow directory cannot stall the other pane.
func (m *Model) refreshPanels(before panelSet) tea.Cmd {
	now := m.visiblePanels()
	var dir, sys, ports tea.Cmd
	if now[PanelFiles] && !before[PanelFiles] || now[PanelDisk] && !before[PanelDisk] {
		dir = m.refreshDirectory()
	}
	if runtime.GOOS == "linux" {
		if now[PanelSys] && !before[PanelSys] && !m.sysLoading {
			m.sysLoading = true
			sys = func() tea.Msg { return readSystem(os.DirFS("/proc")) }
		}
		if now[PanelPorts] && !before[PanelPorts] && !m.portsLoading {
			m.portsLoading = true
			ports = func() tea.Msg { return readPorts(os.DirFS("/proc/net")) }
		}
	}
	return tea.Batch(dir, sys, ports)
}

func (m Model) rowCount(kind PanelKind) int {
	switch kind {
	case PanelFiles:
		return len(m.directory.files)
	case PanelPorts:
		return len(m.ports.rows)
	case PanelCmds:
		return len(commandReference)
	default:
		return 0
	}
}
