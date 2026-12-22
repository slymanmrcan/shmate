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

// Match the open panel names in the footer to their headings.
func (m Model) panelTitle(kind PanelKind) lipgloss.Style {
	switch kind {
	case PanelFiles:
		return m.theme.Info
	case PanelSys:
		return m.theme.Label.Bold(true)
	case PanelPorts:
		return m.theme.OK.Bold(true)
	case PanelCmds:
		return m.theme.Warn.Bold(true)
	default: // Disk
		return m.theme.AccentBld
	}
}

func (m Model) renderSplitPane(kind PanelKind, r Rect, focused bool) string {
	innerW := r.W - 2
	titleStyle, label := m.panelTitle(kind), kind.Label()
	if focused {
		titleStyle = titleStyle.Reverse(true)
		label = m.theme.Glyphs.Active + " " + label
	}
	title := titleStyle.Render(label)
	state := "RO"
	if (kind == PanelFiles || kind == PanelDisk) && m.dirLoading && m.directory.path == "" ||
		kind == PanelPorts && m.portsLoading && len(m.ports.rows) == 0 || kind == PanelSys && m.sysLoading && m.system.memory == "" {
		state = "..."
	}
	action := m.theme.KeyHint.Render("[" + m.theme.Glyphs.Err + "]")
	if !m.mouse {
		action = m.hint(m.menuLabel()+" "+m.shortcuts[panelNames[kind].action], "Close")
	}
	if lipgloss.Width(title)+lipgloss.Width(action)+len(state)+3 <= innerW {
		action = m.theme.Muted.Render(state+"  ") + action
	}
	// Keep the title and close control in place, then use available space for
	// the cursor position and the live sampling interval.
	if n := m.rowCount(kind); n > 0 && (kind == PanelPorts || kind == PanelFiles && m.preview == nil) {
		count := fmt.Sprint(n)
		if kind == PanelFiles && m.directory.truncated || kind == PanelPorts && m.ports.partial {
			count += "+"
		}
		if focused {
			count = fmt.Sprintf("%d/%s", m.selectedRow[kind]+1, count)
		}
		if lipgloss.Width(title)+len(count)+lipgloss.Width(action)+3 <= innerW {
			title += "  " + m.theme.Muted.Render(count)
		}
	}
	if m.pendingTicks[kind] && (kind == PanelSys || kind == PanelPorts) {
		interval := systemInterval
		if kind == PanelPorts {
			interval = portsInterval
		}
		live := m.theme.OK.Render(m.theme.Glyphs.DotOn) + " " + m.theme.Muted.Render(interval.String()) + "  "
		if lipgloss.Width(title+live+action)+1 <= innerW {
			action = live + action
		}
	}
	header := m.justifyLine(title, action, innerW)

	density := ResolveDensity(m.density, r.W)
	if m.density == DensityAuto && (kind == m.bottom || kind == PanelFiles && r.W < 44) {
		density = DensityCompact
	}
	content := m.renderPanelBody(kind, density, innerW, r.H-1, focused)
	return lipgloss.NewStyle().
		Padding(0, 1).
		Width(r.W).
		Height(r.H).
		MaxWidth(r.W).
		MaxHeight(r.H).
		Render(header + "\n" + strings.Join(content, "\n"))
}

func (m Model) renderPanelBody(kind PanelKind, d Density, w, h int, focused bool) []string {
	sel := m.selectedRow[kind]
	var rows []string
	if kind == PanelFiles && m.preview != nil {
		return m.renderPreview(w, h)
	}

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
		_, first, count := m.listWindow(PanelFiles, h, focused)
		for i := first; i < min(first+count, len(files)); i++ {
			rows = append(rows, m.formatFileRow(files[i], d, w, focused && i == sel))
		}

	case PanelSys:
		field := func(label, value string) string {
			return m.justifyLine(m.theme.Label.Render(label), value, w)
		}
		metric := func(label, value string, pct int) string {
			if pct >= 0 && w >= 30 && w >= len(value)+14 {
				bar, _ := m.usageBar(pct)
				return m.justifyLine(m.theme.Label.Render(label)+"  "+bar, value, w)
			}
			return field(label, value)
		}
		cpu := "-"
		if m.system.cpu >= 0 {
			cpu = fmt.Sprintf("%d%%", m.system.cpu)
		}
		rows = append(rows,
			field("HOST", m.truncate(m.host, w-6)),
			field("OS", runtime.GOOS+" / "+runtime.GOARCH),
			metric("CPU", fmt.Sprintf("%s  %d logical", cpu, runtime.NumCPU()), m.system.cpu),
			metric("RAM", m.system.memory, m.system.ram),
		)
		if runtime.GOOS == "linux" {
			rows = append(rows,
				field("LOAD", m.truncate(m.system.load, w-5)),
				field("UP", m.system.uptime),
			)
		}
		rows = append(rows, field("COLORS", m.colorSummary()))
		if m.shell != nil && m.shell.cmd != nil {
			rows = append(rows, field("SHELL", displayText(filepath.Base(m.shell.cmd.Path))),
				field("PTY", fmt.Sprintf("%d x %d", m.shell.screen.Width(), m.shell.screen.Height())),
				field("PID", fmt.Sprint(m.shell.cmd.Process.Pid)))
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
			m.diskUsage(pct, w),
			m.justifyLine(m.theme.Accent.Render("Used"), formatBytes(info.used), w),
			m.justifyLine(m.theme.Accent.Render("Available"), formatBytes(info.available), w),
			m.justifyLine(m.theme.Accent.Render("Total"), formatBytes(info.total), w),
		)

	case PanelCmds:
		rows = append(rows, m.theme.Muted.Render("REFERENCE ONLY"))
		_, first, count := m.listWindow(kind, h, focused)
		for i := first; i < min(first+count, len(commandReference)); i++ {
			c := commandReference[i]
			selected := focused && i == sel
			command, description := m.theme.Accent, m.theme.Muted
			prefix := "  "
			if selected {
				prefix = m.theme.Glyphs.SelectBar + " "
			}
			if c.risk {
				command, description = m.theme.Err, m.theme.Err.Bold(true)
				prefix = m.theme.Glyphs.Warn + " "
				if selected {
					prefix = m.theme.Glyphs.SelectBar + prefix
				}
			}
			line := m.truncate(prefix+c.cmd, w)
			if !selected {
				line = command.Render(line)
			}
			if space := w - lipgloss.Width(line) - 2; (d != DensityCompact || w >= 50) && space >= 5 {
				desc := m.truncate(c.desc, space)
				if c.risk && space < lipgloss.Width(c.desc) {
					desc = "!RISK"
				}
				if !selected {
					desc = description.Render(desc)
				}
				line = m.justifyLine(line, desc, w)
			}
			if selected {
				line = command.Bold(true).Reverse(true).Render(line)
			}
			rows = append(rows, line)
		}
	}

	if len(rows) > h {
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

func (m Model) usageBar(pct int) (string, lipgloss.Style) {
	const width = 8
	filled := min(width, pct*width/100)
	style := m.theme.OK
	switch {
	case pct >= 90:
		style = m.theme.Err
	case pct >= 75:
		style = m.theme.Warn
	}
	bar := style.Render(strings.Repeat(m.theme.Glyphs.BarFill, filled)) +
		m.theme.Muted.Render(strings.Repeat(m.theme.Glyphs.BarEmpty, width-filled))
	return bar, style
}

func (m Model) diskUsage(pct, w int) string {
	bar, style := m.usageBar(pct)
	return m.justifyLine(bar, style.Bold(true).Render(fmt.Sprintf("%d%% used", pct)), w)
}

func (m Model) renderPorts(w, h int, focused bool) []string {
	if m.portsLoading && len(m.ports.rows) == 0 {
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
		if !m.ports.partial {
			lines = append(lines, m.theme.Muted.Render("No matching sockets"))
		}
		return lines
	}
	top, first, count := m.listWindow(PanelPorts, h, focused)
	sel := m.selectedRow[PanelPorts]
	for i := first; i < min(first+count, len(m.ports.rows)); i++ {
		row := m.ports.rows[i]
		local := row.local.String()
		if width := max(1, w-len(row.proto)-3); len(local) > width {
			// Clip the address, keeping the port number readable.
			local = m.theme.Glyphs.Ellipsis + local[len(local)-width+1:]
		}
		selected := focused && i == sel
		proto := fmt.Sprintf("%-4s", row.proto)
		right := local
		if w >= 51 && len(local) <= w-30 {
			scope, _ := row.bindScope()
			if !selected {
				scope = m.theme.Muted.Render(scope)
			}
			right = m.justifyLine(scope, local, max(28, len(local)+7))
		}
		if !selected {
			proto = m.theme.OK.Bold(true).Render(proto)
		}
		left := proto
		if space := w - lipgloss.Width(right) - 9; space >= 8 {
			owner := "-"
			if names := m.ports.owners[row]; len(names) != 0 {
				owner = names[0]
				if len(names) > 1 {
					more := fmt.Sprintf(" +%d", len(names)-1)
					owner = m.truncate(owner, space-len(more)) + more
				}
			}
			left += "  " + m.truncate(owner, space)
		}
		var line string
		if selected {
			line = m.theme.SelectedRow.Render(m.justifyLine(m.theme.Glyphs.SelectBar+" "+left, right, w))
		} else {
			line = m.justifyLine("  "+left, right, w)
		}
		lines = append(lines, line)
	}
	if top+count < h {
		row := m.ports.rows[sel]
		state := "TCP listener"
		if strings.HasPrefix(row.proto, "udp") {
			state = "UDP unconnected"
		}
		_, scope := row.bindScope()
		owners := strings.Join(m.ports.owners[row], ", ")
		if owners == "" {
			owners = "unavailable"
		}
		detail := state + "  " + scope + "  PID " + owners
		lines = append(lines, m.theme.Muted.Render(m.truncate(detail, w)))
	}
	return lines
}
