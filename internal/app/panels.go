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

var panelNames = [...]struct{ title, menu, action string }{
	PanelFiles: {"FILES", "Files", "files"},
	PanelSys:   {"SYS", "System", "system"},
	PanelPorts: {"PORTS", "Ports", "ports"},
	PanelDisk:  {"DISK", "Disk", "disk"},
	PanelCmds:  {"CMDS", "Commands", "commands"},
}

// Label returns the short uppercase panel title.
func (p PanelKind) Label() string {
	if p < PanelFiles || p > PanelCmds {
		return "PANEL"
	}
	return panelNames[p].title
}

// AllPanels returns panels in menu order.
func AllPanels() []PanelKind {
	return []PanelKind{PanelFiles, PanelSys, PanelPorts, PanelDisk, PanelCmds}
}

type panelSet [len(panelNames)]bool

func (m Model) visiblePanels() (visible panelSet) {
	r := m.rects()
	visible[PanelFiles] = r.Files.W > 0
	visible[PanelSys] = r.System.W > 0
	if r.Bottom.W > 0 {
		visible[m.bottom] = true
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
