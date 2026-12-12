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
	if (kind == PanelFiles || kind == PanelDisk) && m.dirLoading ||
		kind == PanelPorts && m.portsLoading || kind == PanelSys && m.sysLoading {
		state = "..."
	}
	action := m.theme.KeyHint.Render("[" + m.theme.Glyphs.Err + "]")
	if !m.mouse {
		action = m.hint(m.menuLabel()+" "+m.shortcuts[panelNames[kind].action], "Close")
	}
	if lipgloss.Width(title)+lipgloss.Width(action)+len(state)+3 <= innerW {
		action = m.theme.Muted.Render(state+"  ") + action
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
		field := func(label, value string) string {
			return m.justifyLine(m.theme.Label.Render(label), value, w)
		}
		rows = append(rows,
			field("HOST", m.truncate(m.host, w-6)),
			field("OS", runtime.GOOS+" / "+runtime.GOARCH),
			field("CPU", fmt.Sprintf("%d logical", runtime.NumCPU())),
		)
		if runtime.GOOS == "linux" {
			rows = append(rows,
				field("RAM", m.system.memory),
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
		for i, c := range commandReference {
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

func (m Model) diskUsage(pct, w int) string {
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
	return m.justifyLine(bar, style.Bold(true).Render(fmt.Sprintf("%d%% used", pct)), w)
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
		var line string
		if focused && i == sel {
			line = m.theme.SelectedRow.Render(m.justifyLine(m.theme.Glyphs.SelectBar+" "+row.proto, local, w))
		} else {
			line = m.justifyLine("  "+m.theme.OK.Bold(true).Render(row.proto), local, w)
		}
		lines = append(lines, line)
	}
	return lines
}
