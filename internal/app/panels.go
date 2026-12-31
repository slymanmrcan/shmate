package app

import (
	"net"
	"os"
	"time"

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

type panelTick PanelKind

const (
	directoryInterval = 2 * time.Second
	systemInterval    = 2 * time.Second
	portsInterval     = 3 * time.Second
)

// A pending tick survives a quick hide/restore. Once hidden it expires without
// reading data or scheduling another tick. Files and Disk share one snapshot.
func (m *Model) scheduleTick(kind PanelKind, interval time.Duration) tea.Cmd {
	if m.pendingTicks[kind] {
		return nil
	}
	m.pendingTicks[kind] = true
	return tea.Tick(interval, func(time.Time) tea.Msg { return panelTick(kind) })
}

func (m *Model) pollPanel(kind PanelKind) tea.Cmd {
	m.pendingTicks[kind] = false
	visible := m.visiblePanels()
	if kind == PanelFiles && (visible[PanelFiles] || visible[PanelDisk]) {
		var check tea.Cmd
		if !m.dirLoading {
			check = m.refreshDirectory()
		}
		return tea.Batch(check, m.scheduleTick(kind, directoryInterval))
	}
	if (kind == PanelSys || kind == PanelPorts) && visible[kind] {
		// Request just this panel, keeping its timer even on a slow snapshot.
		visible[kind] = false
		return m.refreshPanels(visible)
	}
	return nil
}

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
	var dir, sys, ports, dirTick, sysTick, portsTick tea.Cmd
	if now[PanelFiles] && !before[PanelFiles] || now[PanelDisk] && !before[PanelDisk] {
		dir = m.refreshDirectory()
		dirTick = m.scheduleTick(PanelFiles, directoryInterval)
	}
	if now[PanelSys] && !before[PanelSys] {
		sysTick = m.scheduleTick(PanelSys, systemInterval)
		if !m.sysLoading {
			m.sysLoading = true
			sys = func() tea.Msg {
				info := systemSnapshot()
				addrs, _ := net.InterfaceAddrs()
				info.ip = localIP(addrs, os.Getenv("SSH_CONNECTION"))
				return info
			}
		}
	}
	if now[PanelPorts] && !before[PanelPorts] {
		portsTick = m.scheduleTick(PanelPorts, portsInterval)
		if !m.portsLoading {
			m.portsLoading = true
			ports = func() tea.Msg { return portsSnapshot() }
		}
	}
	return tea.Batch(dir, sys, ports, dirTick, sysTick, portsTick)
}

func (m Model) filterablePanel(kind PanelKind) bool {
	return kind == PanelFiles || kind == PanelPorts || kind == PanelCmds
}

func (m Model) rowCount(kind PanelKind) int {
	switch kind {
	case PanelFiles:
		return len(m.visibleFiles())
	case PanelPorts:
		return len(m.visiblePorts())
	case PanelDisk:
		return len(m.directory.mounts)
	case PanelCmds:
		return len(m.visibleCommands())
	default:
		return 0
	}
}

// Shared by drawing and hit testing. Height excludes the pane title.
func (m Model) listWindow(kind PanelKind, height int, focused bool) (top, first, count int) {
	switch kind {
	case PanelFiles:
		top = 1 // path
		if height >= 9 {
			top++ // divider
		}
	case PanelPorts:
		filtering := m.panelFilters[PanelPorts] != "" || (m.filterActive && m.activePanel == PanelPorts)
		rows := m.visiblePorts()
		if m.ports.partial || filtering || height >= 5 && len(rows) > 0 {
			top = 1 // warning, filter or column headings
		}
		if focused && height-top >= 3 && len(rows) > 0 {
			height-- // selected endpoint details
		}
	case PanelDisk:
		if len(m.directory.mounts) > 0 {
			if height >= 5 {
				top = 1 // column headings
			}
			if focused && height-top >= 3 {
				height-- // selected mount details
			}
		}
	case PanelCmds:
		top = 1 // reference notice or filter
	}
	count = max(0, height-top)
	first = max(0, m.selectedRow[kind]+1-count)
	return top, first, count
}
