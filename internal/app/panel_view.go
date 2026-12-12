package app

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

var commandReference = []struct {
	cmd, desc string
	risk      bool
}{
	{"ss -tulnp", "listening ports + PIDs", false},
	{"journalctl -u nginx -n 50", "recent nginx logs", false},
	{"df -hT", "mounted filesystems", false},
	{"lsof -i :443", "who holds port 443", false},
	{"rm -rf <path>", "[IRREVERSIBLE]", true},
}

func (m Model) renderSplitPane(pane *SplitPane, r Rect, focused bool) string {
	if r.W <= 0 || r.H <= 0 {
		return ""
	}
	innerW := max(r.W-2, 1) // Padding(0, 1)

	// Keep the active name and shorten only inactive tabs when space is tight.
	labels := make([]string, len(pane.Tabs))
	for i, kind := range pane.Tabs {
		label := fmt.Sprintf("%d:%s", kind, kind.Label())
		switch {
		case i != pane.ActiveIdx:
			labels[i] = m.theme.Muted.Render(label)
		case focused:
			labels[i] = m.theme.AccentBld.Render(m.theme.Glyphs.Active + " " + label)
		default:
			labels[i] = m.theme.Bold.Render("[" + label + "]")
		}
	}
	tabs := strings.Join(labels, "  ")
	if lipgloss.Width(tabs)+5 > innerW {
		for i, kind := range pane.Tabs {
			if i != pane.ActiveIdx {
				labels[i] = m.theme.Muted.Render(fmt.Sprint(kind))
			}
		}
		tabs = strings.Join(labels, " ")
	}
	activeKind, ok := pane.Active()
	if !ok {
		return clipBox("", r.W, r.H)
	}
	actions := ""
	switch activeKind {
	case PanelPorts, PanelSys:
		if runtime.GOOS == "linux" {
			actions = "RO"
			if activeKind == PanelPorts && m.portsLoading || activeKind == PanelSys && m.sysLoading {
				actions = "..."
			}
		}
	case PanelFiles, PanelDisk:
		actions = "RO"
		if m.dirLoading {
			actions = "..."
		}
	}
	if focused && lipgloss.Width(tabs)+len(actions)+7 <= innerW {
		actions += "  +  x"
	}
	header := m.justifyLine(tabs, m.theme.Muted.Render(actions), innerW)

	effDensity := ResolveDensity(m.density, r.W)
	if m.density == DensityAuto && (m.layout == LayoutBottom || activeKind == PanelFiles && r.W < 44) {
		effDensity = DensityCompact
	}
	contentLines := m.renderPanelBody(activeKind, effDensity, innerW, max(r.H-1, 0), focused)

	all := make([]string, 0, len(contentLines)+1)
	all = append(all, header)
	all = append(all, contentLines...)

	padded := lipgloss.NewStyle().
		Padding(0, 1).
		Width(r.W).
		Height(r.H).
		MaxWidth(r.W).
		MaxHeight(r.H).
		Render(strings.Join(all, "\n"))
	return padded
}

func (m Model) renderPanelBody(kind PanelKind, d Density, w, h int, focused bool) []string {
	sel := m.selectedRow[kind]
	var rows []string

	if kind == PanelFiles || kind == PanelDisk {
		if m.directory.path == "" {
			if m.dirLoading {
				return []string{m.theme.Muted.Render("Loading...")}
			}
			return []string{m.theme.Warn.Render("Directory unavailable")}
		}
		path := m.directory.path
		badge := ""
		if kind == PanelFiles && m.directory.truncated {
			badge = " 256+"
		}
		available := w - len(badge)
		if lipgloss.Width(path) > available {
			path = m.theme.Glyphs.Ellipsis + ansi.TruncateLeft(path, lipgloss.Width(path)-available+1, "")
		}
		parent, folder := filepath.Split(path)
		rows = append(rows, parent+m.theme.AccentBld.Render(folder)+m.theme.Warn.Render(badge))
	}

	switch kind {
	case PanelFiles:
		files := m.directory.files
		if h >= 9 {
			rows = append(rows, m.theme.RepeatH(w, false))
		}
		if m.directory.unreadable {
			rows = append(rows, m.theme.Warn.Render("Cannot read directory"))
		} else if len(files) == 0 {
			rows = append(rows, m.theme.Muted.Render("Empty directory"))
		}
		count := max(0, h-len(rows))
		first := max(0, sel+1-count)
		for i := first; i < min(first+count, len(files)); i++ {
			rows = append(rows, m.formatFileRow(files[i], d, w, focused && i == sel))
		}

	case PanelSys:
		rows = append(rows,
			m.justifyLine("HOST", m.truncate(m.host, w-6), w),
			m.justifyLine("OS", runtime.GOOS+" / "+runtime.GOARCH, w),
			m.justifyLine("CPU", fmt.Sprintf("%d logical", runtime.NumCPU()), w),
		)
		if runtime.GOOS == "linux" {
			rows = append(rows,
				m.justifyLine("RAM", m.system.memory, w),
				m.justifyLine("LOAD", m.truncate(m.system.load, w-5), w),
				m.justifyLine("UP", m.system.uptime, w),
			)
		}
		rows = append(rows, m.justifyLine("COLORS", m.colorSummary(), w))
		if m.shell != nil && m.shell.cmd != nil {
			rows = append(rows, m.justifyLine("SHELL", displayText(filepath.Base(m.shell.cmd.Path)), w),
				m.justifyLine("PTY", fmt.Sprintf("%d x %d", m.shell.screen.Width(), m.shell.screen.Height()), w),
				m.justifyLine("PID", fmt.Sprint(m.shell.cmd.Process.Pid), w))
		}

	case PanelPorts:
		return m.renderPorts(w, h, focused)

	case PanelDisk:
		info := m.directory
		if info.total == 0 {
			rows = append(rows, m.theme.Warn.Render("Storage unavailable"))
			break
		}
		pct := int(float64(info.used) * 100 / float64(info.total))
		rows = append(rows,
			m.justifyLine(m.bar(pct, pct >= 75), fmt.Sprintf("%d%% used", pct), w),
			m.justifyLine("Used", formatBytes(info.used), w),
			m.justifyLine("Available", formatBytes(info.available), w),
			m.justifyLine("Total", formatBytes(info.total), w),
		)

	case PanelCmds:
		rows = append(rows, m.theme.Muted.Render("REFERENCE ONLY"))
		for i, c := range commandReference {
			selected := focused && i == sel
			prefix := "  "
			switch {
			case selected && c.risk:
				prefix = m.theme.Glyphs.SelectBar + m.theme.Glyphs.Warn + " "
			case selected:
				prefix = m.theme.Glyphs.SelectBar + " "
			case c.risk:
				prefix = m.theme.Warn.Render(m.theme.Glyphs.Warn) + " "
			}
			line := m.truncate(prefix+c.cmd, w)
			if space := w - lipgloss.Width(line) - 2; d != DensityCompact && space >= 5 {
				desc := m.truncate(c.desc, space)
				if c.risk && space < lipgloss.Width(c.desc) {
					desc = "!RISK"
				}
				if !selected {
					desc = m.theme.Muted.Render(desc)
				}
				line = m.justifyLine(line, desc, w)
			}
			if selected {
				line = m.theme.SelectedRow.Render(line)
			}
			rows = append(rows, line)
		}
	}

	// Keep the reference heading fixed as a short drawer scrolls.
	if len(rows) > h {
		heading := 0
		if kind == PanelCmds {
			heading = 1
		}
		start := max(0, sel+1-(h-heading))
		if start > 0 && h > heading {
			rows = append(rows[:heading], rows[heading+start:]...)
		}
		rows = rows[:h]
	}
	for i, row := range rows {
		rows[i] = m.truncate(row, w)
	}
	return rows
}

// Report the outer terminal's profile. The shell inside the PTY has its own TERM.
func (m Model) colorSummary() string {
	var label string
	switch m.colors {
	case colorprofile.ANSI:
		label = "ANSI 16"
	case colorprofile.ANSI256:
		label = "ANSI 256"
	case colorprofile.TrueColor:
		label = "TrueColor"
	case colorprofile.Unknown:
		return "Detecting..."
	default:
		return "Monochrome"
	}
	dot := m.theme.Glyphs.DotOn
	return m.theme.Info.Render(dot) + m.theme.Accent.Render(dot) + m.theme.OK.Render(dot) +
		m.theme.Warn.Render(dot) + m.theme.Err.Render(dot) + " " + label
}

func (m Model) formatFileRow(f fileRow, d Density, w int, selected bool) string {
	name, size := f.name, f.size
	style := m.theme.Primary
	marker := " "
	if f.dir {
		marker, size, style = m.theme.Glyphs.Active, "DIR", m.theme.Info
	}
	meta := size
	if f.err {
		marker, style = m.theme.Glyphs.Warn, m.theme.Err
	} else {
		switch d {
		case DensityNormal:
			meta = fmt.Sprintf("%4s  %s", meta, f.perm)
		case DensityExpanded:
			meta = fmt.Sprintf("%4s  %s  %s", meta, f.perm, f.owner)
		}
	}
	if lipgloss.Width(meta)+10 > w {
		// Preserve the name when manual density would crowd it out.
		meta = size
	}
	// Keep the directory marker and slash even when a name is clipped.
	if f.dir {
		name = m.truncate(strings.TrimSuffix(name, "/"), max(1, w-lipgloss.Width(meta)-5)) + "/"
	}
	if selected {
		return m.theme.SelectedRow.Render(m.justifyLine(m.theme.Glyphs.SelectBar+marker+" "+name, meta, w))
	}
	return m.justifyLine(style.Render(" "+marker+" "+name), m.theme.Muted.Render(meta), w)
}

func (m Model) bar(pct int, warn bool) string {
	const width = 8
	filled := pct * width / 100
	if filled > width {
		filled = width
	}
	s := strings.Repeat(m.theme.Glyphs.BarFill, filled) + strings.Repeat(m.theme.Glyphs.BarEmpty, width-filled)
	if warn {
		return m.theme.Warn.Render(s)
	}
	return m.theme.Accent.Render(s)
}

func (m Model) renderPorts(w, h int, focused bool) []string {
	if m.portsLoading {
		return []string{m.theme.Muted.Render("Loading...")}
	}
	if m.ports.unavailable {
		return []string{m.theme.Warn.Render("Socket data unavailable")}
	}
	var lines []string
	if m.ports.partial {
		lines = append(lines, m.theme.Warn.Render("Partial list"))
	}
	if len(m.ports.rows) == 0 {
		if runtime.GOOS != "linux" {
			return []string{m.theme.Muted.Render("Requires Linux /proc")}
		}
		if !m.ports.partial {
			lines = append(lines, m.theme.Muted.Render("No matching sockets"))
		}
		return lines
	}
	count := max(0, h-len(lines))
	sel := m.selectedRow[PanelPorts]
	first := max(0, sel+1-count)
	for i := first; i < min(first+count, len(m.ports.rows)); i++ {
		row := m.ports.rows[i]
		local := row.local.String()
		if width := max(1, w-len(row.proto)-3); len(local) > width {
			// Clip the address, keeping the port number readable.
			local = m.theme.Glyphs.Ellipsis + local[len(local)-width+1:]
		}
		line := m.justifyLine("  "+row.proto, local, w)
		if focused && i == sel {
			line = m.theme.SelectedRow.Render(m.theme.Glyphs.SelectBar + line[1:])
		}
		lines = append(lines, line)
	}
	return lines
}
