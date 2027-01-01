package app

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type commandEntry struct {
	category, cmd, desc string
	risk                bool
}

var commandReference = []commandEntry{
	{"network", "ss -tulnp", "listening ports + PIDs", false},
	{"logs", "journalctl -u nginx -n 50", "recent nginx logs", false},
	{"logs", "journalctl -f -p err", "follow system errors", false},
	{"systemd", "systemctl status nginx", "service state + recent log", false},
	{"systemd", "systemctl --failed", "list failed units", false},
	{"storage", "df -hT", "mounted filesystems", false},
	{"storage", "du -sh * | sort -h", "directory sizes sorted", false},
	{"storage", "lsblk -f", "block devices + mount points", false},
	{"files", "find . -maxdepth 2 -size +50M", "large files nearby", false},
	{"network", "lsof -i :443", "who holds port 443", false},
	{"network", "curl -I https://example.com", "inspect HTTP headers", false},
	{"network", "dig +short example.com", "DNS lookup", false},
	{"processes", "ps aux --sort=-%mem | head", "top processes by memory", false},
	{"processes", "free -h", "RAM and swap summary", false},
	{"logs", "dmesg -T | tail -n 30", "recent kernel messages", false},
	{"docker", "docker ps --format 'table {{.Names}}\\t{{.Status}}\\t{{.Ports}}'", "running containers", false},
	{"security", "last -n 15", "recent login sessions", false},
	{"files", "rm -rf <path>", "[IRREVERSIBLE]", true},
}

func (m Model) visibleCommands() []commandEntry {
	filter := m.panelFilters[PanelCmds]
	if filter == "" {
		return commandReference
	}
	needle := strings.ToLower(filter)
	out := make([]commandEntry, 0, len(commandReference))
	for _, entry := range commandReference {
		if strings.Contains(strings.ToLower(entry.cmd), needle) ||
			strings.Contains(strings.ToLower(entry.desc), needle) ||
			strings.Contains(strings.ToLower(entry.category), needle) {
			out = append(out, entry)
		}
	}
	return out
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

func (m Model) panelHeading(kind PanelKind, focused bool, width int) string {
	titleStyle, label := m.panelTitle(kind), kind.Label()
	if focused {
		titleStyle = titleStyle.Reverse(true)
		label = m.theme.Glyphs.Active + " " + label
	}
	title := titleStyle.Render(label)
	if n := m.rowCount(kind); n > 0 && (kind == PanelPorts || kind == PanelDisk || kind == PanelFiles && m.preview == nil) {
		count := fmt.Sprint(n)
		if kind == PanelFiles && m.directory.truncated || kind == PanelPorts && m.ports.partial {
			count += "+"
		}
		if focused {
			count = fmt.Sprintf("%d/%s", m.selectedRow[kind]+1, count)
		}
		if lipgloss.Width(title)+len(count)+2 <= width {
			title += "  " + m.theme.Muted.Render(count)
		}
	}
	return title
}

// Leave room for the Ports count and focus marker. Tab starts stay put
// when switching panels, except when a long selection count needs space.
func (m Model) drawerTabs(focused bool) (string, []statusControl) {
	var title strings.Builder
	var tabs []statusControl
	width := m.rects().Bottom.W
	if m.panelOnly && width < 23 {
		return m.panelTitle(m.bottom).Reverse(true).Render(m.bottom.Label()), nil
	}
	end := 1 // left padding
	for _, tab := range []struct {
		kind  PanelKind
		start int
	}{{PanelPorts, 1}, {PanelDisk, 16}, {PanelCmds, 26}} {
		kind := tab.kind
		name := panelNames[kind]
		text := m.theme.Muted.Render(name.menu)
		start := tab.start
		if m.panelOnly && width < 42 {
			start = 1
			text = m.theme.Muted.Render(name.title)
			if kind == m.bottom {
				text = m.panelTitle(kind).Reverse(true).Render("[" + name.title + "]")
			}
		} else if kind == m.bottom {
			edge := m.panelTitle(kind).Render
			text = edge("[") + m.panelHeading(kind, focused, width) + edge("]")
		}
		if kind != PanelPorts {
			start = max(start, end+1)
		}
		title.WriteString(strings.Repeat(" ", start-end))
		title.WriteString(text)
		end = start + lipgloss.Width(text)
		if kind != m.bottom {
			tabs = append(tabs, statusControl{action: name.action, text: text, start: start, end: end})
		}
	}
	return title.String(), tabs
}

func (m Model) renderSplitPane(kind PanelKind, r Rect, focused bool) string {
	innerW := r.W - 2
	state := "RO"
	if (kind == PanelFiles || kind == PanelDisk) && m.dirLoading && m.directory.path == "" ||
		kind == PanelPorts && m.portsLoading && len(m.ports.rows) == 0 || kind == PanelSys && m.sysLoading && m.system.memory == "" {
		state = "..."
	}
	action := m.theme.KeyHint.Render("[" + m.theme.Glyphs.Err + "]")
	if m.panelOnly {
		action = m.theme.Muted.Render(state)
	} else if !m.capturesMouse() {
		action = m.hint(m.menuLabel()+" "+m.shortcuts[panelNames[kind].action], "Close")
	}
	var title string
	if kind == m.bottom {
		title, _ = m.drawerTabs(focused)
	} else {
		title = m.panelHeading(kind, focused, innerW-lipgloss.Width(action)-len(state)-3)
	}
	if !m.panelOnly && lipgloss.Width(title)+lipgloss.Width(action)+len(state)+3 <= innerW {
		action = m.theme.Muted.Render(state+"  ") + action
	}
	timer, interval := kind, systemInterval
	switch kind {
	case PanelFiles, PanelDisk:
		timer, interval = PanelFiles, directoryInterval
	case PanelPorts:
		interval = portsInterval
	}
	if m.pendingTicks[timer] {
		live := m.theme.OK.Render(m.theme.Glyphs.DotOn) + " " + m.theme.Muted.Render(interval.String()) + "  "
		if lipgloss.Width(title+live+action)+1 <= innerW {
			action = live + action
		}
	}
	gap := innerW - lipgloss.Width(title) - lipgloss.Width(action)
	header := m.justifyLine(title, action, innerW)
	if gap >= 5 {
		header = title + " " + m.theme.RepeatH(gap-2, focused) + " " + action
	}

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

	if kind == PanelDisk && len(m.directory.mounts) > 0 {
		return m.renderDisk(w, h, focused)
	}

	if kind == PanelFiles || kind == PanelDisk {
		if m.directory.path == "" {
			if m.dirLoading {
				return []string{m.theme.Muted.Render("Loading...")}
			}
			return []string{m.theme.Warn.Render("Directory unavailable")}
		}
		if kind == PanelFiles && m.filterActive && m.activePanel == PanelFiles {
			rows = append(rows, m.filterInput(PanelFiles, w))
		} else {
			path := m.directory.path
			badge := ""
			extra := ""
			if kind == PanelFiles {
				if m.directory.truncated {
					badge = " 256+"
				}
				if f := m.panelFilters[PanelFiles]; f != "" {
					extra += " " + m.filterTag(f, w)
				}
				if m.hideDotfiles {
					extra += " [-.]"
				}
				if m.browsing != "" {
					extra += " [browse]"
				}
			}
			available := max(1, w-lipgloss.Width(badge)-lipgloss.Width(extra))
			path = m.truncateLeft(path, available)
			parent, folder := filepath.Split(path)
			rows = append(rows, parent+m.theme.AccentBld.Render(folder)+m.theme.Accent.Render(extra)+m.theme.Warn.Render(badge))
		}
	}

	switch kind {
	case PanelFiles:
		files := m.visibleFiles()
		if h >= 9 {
			rows = append(rows, m.theme.RepeatH(w, false))
		}
		if m.directory.unreadable {
			rows = append(rows, m.theme.Warn.Render("Cannot read directory"))
		} else if len(files) == 0 {
			if len(m.directory.files) > 0 {
				rows = append(rows, m.theme.Muted.Render("No matching files"))
			} else {
				rows = append(rows, m.theme.Muted.Render("Empty directory"))
			}
		}
		_, first, count := m.listWindow(PanelFiles, h, focused)
		for i := first; i < min(first+count, len(files)); i++ {
			rows = append(rows, m.formatFileRow(files[i], d, w, focused && i == sel))
		}

	case PanelSys:
		field := func(label, value string) string {
			return m.justifyLine(m.theme.Label.Render(label), value, w)
		}
		metric := func(label, detail string, pct int, history []int, style lipgloss.Style) string {
			value := "--"
			if pct >= 0 {
				value = fmt.Sprintf("%d%%", pct)
			}
			if detail != "" && detail != "-" && len(value)+len(detail)+6 <= w {
				value += "  " + detail
			}
			left := m.theme.Label.Render(label)
			if len(history) > 0 && w >= 6+trendWidth+len(value) {
				left += "  " + style.Render(m.trend(history))
			}
			return m.justifyLine(left, value, w)
		}
		rows = append(rows,
			metric("CPU", fmt.Sprintf("%d logical", runtime.NumCPU()), m.system.cpu, m.cpuHistory, m.theme.OK),
			metric("RAM", m.system.memory, m.system.ram, m.ramHistory, m.theme.Info),
		)
		if m.panelOnly {
			rows = append(rows, metric("DISK", "", m.directory.usedPercent(), nil, m.theme.Accent))
		}
		if h >= 12 {
			rows = append(rows, m.theme.RepeatH(w, false))
		}
		osName := m.system.osName
		if osName == "" {
			osName = runtime.GOOS + " / " + runtime.GOARCH
		}
		ip := m.system.ip
		if ip == "" {
			ip = "-"
		}
		rows = append(rows,
			field("HOST", m.truncate(m.host, w-6)),
			field("OS", m.truncate(osName, w-4)),
			field("IP", m.truncate(ip, w-4)),
		)
		if m.system.load != "" {
			updates, reboot := "-", m.system.reboot
			if m.system.updates >= 0 {
				updates = fmt.Sprintf("%d available", m.system.updates)
				if m.system.updates > 0 {
					updates = m.theme.Warn.Render(updates)
				}
			}
			if reboot == "Required" {
				reboot = m.theme.Err.Bold(true).Render(reboot)
			}
			rows = append(rows,
				field("LOAD", m.truncate(m.system.load, w-5)),
				field("UP", m.system.uptime),
				field("UPDATES", updates),
				field("REBOOT", reboot),
			)
		}
		if m.shell != nil && m.shell.cmd != nil {
			if h >= len(rows)+3 {
				rows = append(rows, m.theme.RepeatH(w, false))
			}
			rows = append(rows, field("SHELL", m.truncate(displayText(filepath.Base(m.shell.cmd.Path)), w-6)),
				field("PTY", fmt.Sprintf("%d x %d", m.shell.screen.Width(), m.shell.screen.Height())))
		}

	case PanelPorts:
		return m.renderPorts(w, h, focused)

	case PanelDisk:
		info := m.directory
		if info.total == 0 {
			rows = append(rows, m.theme.Warn.Render("Storage unavailable"))
			break
		}
		rows = append(rows,
			m.diskUsage(info.usedPercent(), w),
			m.justifyLine(m.theme.Accent.Render("Used"), formatBytes(info.used), w),
			m.justifyLine(m.theme.Accent.Render("Available"), formatBytes(info.available), w),
			m.justifyLine(m.theme.Accent.Render("Total"), formatBytes(info.total), w),
		)

	case PanelCmds:
		if m.filterActive && m.activePanel == PanelCmds {
			rows = append(rows, m.filterInput(PanelCmds, w))
		} else if f := m.panelFilters[PanelCmds]; f != "" {
			rows = append(rows, m.theme.Muted.Render("REFERENCE ONLY")+" "+m.theme.Accent.Render(m.filterTag(f, w)))
		} else {
			rows = append(rows, m.theme.Muted.Render("REFERENCE ONLY"))
		}
		cmds := m.visibleCommands()
		if len(cmds) == 0 {
			rows = append(rows, m.theme.Muted.Render("No matching commands"))
			break
		}
		_, first, count := m.listWindow(kind, h, focused)
		for i := first; i < min(first+count, len(cmds)); i++ {
			c := cmds[i]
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

func (m Model) trend(history []int) string {
	levels := m.theme.Glyphs.Trend
	var out strings.Builder
	out.WriteString(strings.Repeat(" ", trendWidth-len(history)))
	for _, pct := range history {
		if pct < 0 {
			out.WriteByte(' ')
		} else {
			out.WriteRune(levels[min(pct*len(levels)/100, len(levels)-1)])
		}
	}
	return out.String()
}

func (m Model) usageBar(pct int) (string, lipgloss.Style) {
	const width = 8
	filled := min(width, max(0, pct)*width/100)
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

func (m Model) renderDisk(w, h int, focused bool) []string {
	mounts := m.directory.mounts
	if len(mounts) == 0 {
		return []string{m.theme.Warn.Render("Storage unavailable")}
	}
	var lines []string
	top, first, count := m.listWindow(PanelDisk, h, focused)
	usage := func(mt mountInfo) string {
		if mt.stalled {
			return "not responding"
		}
		return formatBytes(mt.used) + " / " + formatBytes(mt.total)
	}
	// Share one width between the visible rows so that the bars line up.
	usageWidth := len("USED / TOTAL")
	for _, mt := range mounts[first:min(first+count, len(mounts))] {
		usageWidth = max(usageWidth, len(usage(mt)))
	}
	if top > 0 {
		header := m.justifyLine("  MOUNT", "USED / TOTAL", w)
		if w >= 52 {
			header = m.justifyLine("  MOUNT", fmt.Sprintf("%-15s%*s", "USAGE", usageWidth, "USED / TOTAL"), w)
		}
		lines = append(lines, m.theme.Muted.Render(header))
	}
	sel := min(m.selectedRow[PanelDisk], len(mounts)-1)
	for i := first; i < min(first+count, len(mounts)); i++ {
		mt := mounts[i]
		pct := mt.usedPercent()
		selected := focused && i == sel
		used := fmt.Sprintf("%*s", usageWidth, usage(mt))
		pctText := "  --"
		if pct >= 0 {
			pctText = fmt.Sprintf("%3d%%", pct)
		}
		bar, style := m.usageBar(pct)
		if selected {
			bar = ansi.Strip(bar) // one reversed style covers the whole row
		} else {
			pctText, used = style.Bold(true).Render(pctText), m.theme.Muted.Render(used)
		}
		right := pctText + " " + used
		if w >= 52 {
			right = bar + " " + pctText + "  " + used
		}
		mount := m.truncateLeft(mt.mount, max(1, w-lipgloss.Width(right)-4))
		if selected {
			lines = append(lines, m.theme.SelectedRow.Render(m.justifyLine(m.theme.Glyphs.SelectBar+" "+mount, right, w)))
		} else {
			lines = append(lines, m.justifyLine("  "+m.theme.Accent.Render(mount), right, w))
		}
	}
	if top+count < h {
		mt := mounts[sel]
		detail := fmt.Sprintf("%s  Used %s  Avail %s  Total %s",
			mt.fsType, formatBytes(mt.used), formatBytes(mt.available), formatBytes(mt.total))
		if mt.stalled {
			detail = mt.fsType + "  This filesystem is not responding"
		}
		lines = append(lines, m.theme.Muted.Render(m.truncate(detail, w)))
	}
	return lines
}

// Show the end of a long filter, where the next character goes.
func (m Model) filterInput(kind PanelKind, w int) string {
	return m.theme.AccentBld.Render("/" + m.truncateLeft(m.panelFilters[kind], max(1, w-2)) + "_")
}

func (m Model) filterTag(filter string, w int) string {
	return "[/" + m.truncate(filter, max(1, w/2-3)) + "]"
}

func (m Model) renderPorts(w, h int, focused bool) []string {
	if m.portsLoading && len(m.ports.rows) == 0 {
		return []string{m.theme.Muted.Render("Loading...")}
	}
	if m.ports.unavailable {
		return []string{m.theme.Warn.Render("Socket data unavailable")}
	}
	rows := m.visiblePorts()
	filtering := m.filterActive && m.activePanel == PanelPorts
	filter := m.panelFilters[PanelPorts]
	var lines []string
	top, first, count := m.listWindow(PanelPorts, h, focused)
	const endpointWidth = 28
	if filtering {
		lines = append(lines, m.filterInput(PanelPorts, w))
	} else if m.ports.partial {
		line := m.theme.Warn.Render("Partial list")
		if filter != "" {
			line += " " + m.theme.Accent.Render(m.filterTag(filter, w))
		}
		lines = append(lines, line)
	} else if filter != "" {
		lines = append(lines, m.theme.Accent.Render(m.filterTag(filter, w)))
	} else if top > 0 && len(rows) > 0 {
		header := m.justifyLine("  TYPE", "ADDRESS", w)
		if w >= 51 {
			header = m.justifyLine("  TYPE  PID / PROCESS", m.justifyLine("SCOPE", "ADDRESS", endpointWidth), w)
		}
		lines = append(lines, m.theme.Muted.Render(header))
	}
	if len(rows) == 0 {
		if !m.ports.partial || filtering || filter != "" {
			lines = append(lines, m.theme.Muted.Render("No matching sockets"))
		}
		return lines
	}
	sel := min(m.selectedRow[PanelPorts], len(rows)-1)
	for i := first; i < min(first+count, len(rows)); i++ {
		row := rows[i]
		proto := fmt.Sprintf("%-4s", row.proto)
		local := row.local.String()
		if width := max(1, w-len(proto)-3); len(local) > width {
			// Clip the address, keeping the port number readable.
			local = m.theme.Glyphs.Ellipsis + local[len(local)-width+1:]
		}
		selected := focused && i == sel
		right := local
		if w >= 51 && len(local) <= w-30 {
			scope, _ := row.bindScope()
			if !selected {
				style := m.theme.Muted
				if scope == "ANY" {
					style = m.theme.Warn
				}
				scope = style.Render(scope)
			}
			right = m.justifyLine(scope, local, max(endpointWidth, len(local)+7))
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
		row := rows[sel]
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
