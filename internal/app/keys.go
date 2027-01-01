package app

import (
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	// Some terminals send distinct Ctrl+digits without a capability report.
	// Never infer Ctrl from a bare digit, Escape or a legacy control byte.
	msg.Mod &^= tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock
	m.notice = ""
	digit := msg.Mod == tea.ModCtrl && msg.Code >= '0' && msg.Code <= '9'
	key := msg.String()
	if m.focus == FocusOutput {
		if key == "esc" || key == "q" {
			m.outputText = ""
			if m.returnFocus == FocusHistory && m.scroll > 0 {
				m.focus = FocusHistory
			} else {
				m.focus = FocusTerm
			}
		}
		return nil
	}
	// A job can start or stop without printing anything between keystrokes.
	if m.focus == FocusTerm && m.shell != nil && (digit || key == "ctrl+q") {
		m.foregroundJob = m.shell.hasForegroundJob()
	}
	if digit && len(m.directShortcuts) > 0 {
		m.ctrlDigits = true
		if !m.programFocused() && !m.rects().Narrow && m.canUsePanels() {
			key := "ctrl+" + string(msg.Code)
			for action, binding := range m.directShortcuts {
				if binding != key {
					continue
				}
				if !msg.IsRepeat {
					m.activateControl(action)
				}
				return nil
			}
		}
	}
	if key == "ctrl+q" && m.focus != FocusPrefix && m.quickQuitEnabled() {
		if msg.IsRepeat || m.focus == FocusQuitConfirm {
			return nil
		}
		return m.requestQuit()
	}
	switch m.focus {
	case FocusHistory, FocusMOTD:
		if m.focus == FocusHistory && m.historySearchActive {
			m.handleHistorySearchKey(msg)
			return nil
		}
		if key == m.shortcuts["menu"] {
			m.openMenu()
			return nil
		}
		if m.focus == FocusMOTD {
			switch key {
			case "esc", "q", "ctrl+c":
				m.focus = FocusTerm
			default:
				m.motd.handleKey(key, m.rects().Term)
			}
			return nil
		}
		page := max(1, m.rects().Term.H-1)
		switch key {
		case "/":
			m.historySearchActive = true
			m.historySearch = ""
			m.historyMatches = nil
			m.historyMatchIdx = -1
			return nil
		case "n":
			m.jumpHistoryMatch(-1)
			return nil
		case "N":
			m.jumpHistoryMatch(1)
			return nil
		case "k", "up":
			m.scroll++
		case "j", "down":
			m.scroll--
		case "pgup", "b":
			m.scroll += page
		case "pgdown", "space":
			m.scroll -= page
		case "esc":
			if m.historySearch == "" {
				m.scroll = 0
			}
			m.clearHistorySearch()
		case "q", "ctrl+c":
			m.clearHistorySearch()
			m.scroll = 0
		}
		m.scroll = min(m.scroll, m.shell.screen.ScrollbackLen())
		if m.scroll <= 0 {
			m.clearHistorySearch()
			m.scroll, m.focus = 0, FocusTerm
		}
	case FocusQuitConfirm:
		if !msg.IsRepeat && (key == "y" || key == "Y") {
			return tea.Quit
		}
		m.focus = m.returnFocus
	case FocusPrefix:
		return m.handlePrefixKey(msg)
	case FocusTerm, FocusPanel:
		switch {
		case !m.panelOnly && key == m.shortcuts["menu"]:
			m.openMenu()
		case m.focus == FocusPanel || m.readOnly():
			if m.focus == FocusPanel && m.filterActive && m.filterablePanel(m.activePanel) {
				m.handlePanelFilterKey(msg)
				return nil
			}
			if key == m.shortcuts["refresh"] {
				m.preview = nil
				return m.refreshPanels(panelSet{})
			}
			if key == m.shortcuts["quit"] {
				return m.requestQuit()
			}
			if m.focus == FocusPanel {
				if m.preview != nil && m.preview.handleKey(key, m.rects().previewArea()) {
					return nil
				}
				if m.preview != nil && (key == "esc" || key == "backspace" || key == "h" || key == "left") {
					m.preview = nil
					return nil
				}
				if m.preview == nil {
					if key == "enter" && m.activePanel == PanelFiles && !m.readOnly() {
						return m.openPreview()
					}
					if m.filterablePanel(m.activePanel) && key == "esc" && m.panelFilters[m.activePanel] != "" {
						m.panelFilters[m.activePanel] = ""
						m.clampSelection(m.activePanel)
						return nil
					}
					if m.activePanel == PanelFiles && key == "esc" && m.browsing != "" {
						return m.browse(m.directory.shellPath, "")
					}
					if cmd, handled := m.handlePanelAction(key); handled {
						return cmd
					}
				}
				m.handlePanelKey(key)
			} else if key == "tab" {
				m.toggleFocus()
			}
		case m.shell != nil:
			m.shell.sendKey(msg)
			if msg.Code == tea.KeyEnter && !m.shell.screen.IsAltScreen() {
				// Give the shell time to change directory or start a silent job.
				return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return afterEnterMsg{} })
			}
		}
	}
	return nil
}

// Only the configured menu prefix stays reserved inside another program.
func (m Model) programFocused() bool {
	return m.focus == FocusTerm && m.shell != nil && (m.foregroundJob || m.shell.screen.IsAltScreen())
}

// Keep existing custom menu bindings in preference to built-in shortcuts.
func (m Model) menuKeyAvailable(key string) bool {
	for _, bound := range m.shortcuts {
		if bound == key {
			return false
		}
	}
	return true
}

func (m Model) hasOutputShortcut() bool {
	return m.shell != nil && !m.shell.screen.IsAltScreen() && m.menuKeyAvailable("c")
}

func (m Model) quickQuitEnabled() bool {
	return m.shortcuts["quit"] == "q" && m.shortcuts["menu"] != "ctrl+q" && !m.programFocused()
}

func (m Model) canUsePanels() bool {
	return m.bodyFocus() == FocusTerm || m.bodyFocus() == FocusPanel
}

// Direct shortcuts and clicks use the same actions as the keyboard menu.
func (m *Model) activateControl(action string) {
	if m.panelOnly {
		m.handlePanelKey(m.shortcuts[action])
		return
	}
	if m.focus == FocusPrefix {
		m.focus = m.returnFocus
	}
	if action == "menu" {
		m.openMenu()
		return
	}
	m.handleLayoutKey(m.shortcuts[action])
}

func (m *Model) handleClick(msg tea.MouseClickMsg) tea.Cmd {
	r := m.rects()
	x, y := msg.X, msg.Y
	if !m.capturesMouse() || msg.Button != tea.MouseLeft || msg.Mod != 0 ||
		x < 0 || x >= m.width || y < 0 || y >= m.height {
		return nil
	}
	if m.focus == FocusQuitConfirm {
		if !m.panelOnly && y == m.height-2 {
			yes, cancel := m.confirmControls(r.Status.W)
			switch {
			case yes.contains(x):
				return tea.Quit
			case cancel.contains(x):
				m.focus = m.returnFocus
			}
		}
		return nil
	}
	if r.Status.H > 0 && y == m.height-3 && m.quitControl(r.Status.W).contains(x) {
		return m.requestQuit()
	}
	if !m.canUsePanels() {
		return nil
	}
	if y == m.height-2 && (m.focus == FocusTerm || m.focus == FocusPrefix) {
		for _, item := range m.panelControls(r.Status.W) {
			if item.contains(x) {
				if item.action == "copy" {
					return m.showPlainOutput()
				}
				m.activateControl(item.action)
				break
			}
		}
		return nil
	}
	if x < r.Term.W && y < r.Term.H {
		m.focus = FocusTerm
		return nil
	}
	// Anchor hit boxes to the outer edges, also when no shell is drawn.
	bodyHeight := m.height - r.Status.H
	for _, pane := range []struct {
		kind      PanelKind
		rect      Rect
		left, top int
	}{
		{PanelFiles, r.Files, m.width - r.Files.W, 0},
		{PanelSys, r.System, m.width - r.System.W, bodyHeight - r.System.H},
		{m.bottom, r.Bottom, 0, bodyHeight - r.Bottom.H},
	} {
		right := pane.left + pane.rect.W
		if pane.rect.W == 0 || y < pane.top || y >= pane.top+pane.rect.H || x <= pane.left || x >= right-1 {
			continue
		}
		focused := m.bodyFocus() == FocusPanel && m.activePanel == pane.kind
		if y > pane.top {
			if pane.kind == PanelFiles && m.preview != nil {
				return nil
			}
			top, first, count := m.listWindow(pane.kind, pane.rect.H-1, focused)
			row := y - pane.top - 1 - top
			if row >= 0 && row < count && first+row < m.rowCount(pane.kind) {
				m.selectedRow[pane.kind] = first + row
				m.focus, m.activePanel = FocusPanel, pane.kind
			}
			return nil
		}
		if !m.panelOnly && x >= right-4 {
			m.activateControl(panelNames[pane.kind].action)
			return nil
		}
		// Switching tabs keeps shell input. The active title still focuses the panel.
		if pane.kind == m.bottom {
			_, tabs := m.drawerTabs(focused)
			for _, tab := range tabs {
				if tab.contains(x) {
					m.activateControl(tab.action)
					return nil
				}
			}
		}
		m.focus, m.activePanel = FocusPanel, pane.kind
		break
	}
	return nil
}

// Scrolling never changes where typed keys are sent.
func (m *Model) handleWheel(msg tea.MouseWheelMsg) {
	if !m.capturesMouse() || m.focus != FocusPanel || msg.Mod != 0 || msg.X < 0 || msg.X >= m.width {
		return
	}
	r := m.rects()
	switch m.activePanel {
	case PanelFiles:
		if msg.X < m.width-r.Files.W || msg.Y < 0 || msg.Y >= r.Files.H {
			return
		}
	case PanelPorts, PanelDisk, PanelCmds:
		end := m.height - r.Status.H
		if msg.X >= r.Bottom.W || msg.Y < end-r.Bottom.H || msg.Y >= end {
			return
		}
	default:
		return
	}
	var key string
	switch msg.Button {
	case tea.MouseWheelUp:
		key = "up"
	case tea.MouseWheelDown:
		key = "down"
	default:
		return
	}
	if m.preview != nil {
		m.preview.handleKey(key, r.previewArea())
	} else {
		m.handlePanelKey(key)
	}
}

func (m *Model) openMenu() {
	m.returnFocus, m.focus = m.focus, FocusPrefix
	m.menuPanel = m.activePanel
	if m.menuPanel == 0 {
		m.menuPanel = PanelFiles
	}
}

func (m *Model) requestQuit() tea.Cmd {
	if !m.confirmQuit {
		return tea.Quit
	}
	if m.focus != FocusPrefix {
		m.returnFocus = m.focus
	}
	m.focus = FocusQuitConfirm
	return nil
}

func (m Model) panelShortcut(key string) (PanelKind, bool) {
	for _, kind := range AllPanels() {
		if key == m.shortcuts[panelNames[kind].action] {
			return kind, true
		}
	}
	return 0, false
}

func (m *Model) showPlainOutput() tea.Cmd {
	if m.focus == FocusPrefix {
		m.focus = m.returnFocus
	}
	if m.shell == nil {
		return nil
	}
	scroll := 0
	if m.focus == FocusHistory {
		scroll = m.scroll
	}
	text := m.shell.visibleScreen(scroll)
	if text == "" {
		return nil
	}
	m.returnFocus = m.focus
	m.focus = FocusOutput
	m.outputText = text
	return tea.SetClipboard(text)
}

func (m *Model) handlePrefixKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	m.focus = m.returnFocus
	switch {
	case key == m.shortcuts["quit"]:
		return m.requestQuit()
	case key == "c" && (m.focus == FocusTerm || m.focus == FocusHistory) && m.hasOutputShortcut():
		return m.showPlainOutput()
	case m.focus == FocusHistory || m.focus == FocusMOTD:
		return nil
	case key == m.shortcuts["refresh"]:
		return m.refreshPanels(panelSet{})
	case m.focus == FocusTerm && m.shell != nil && (key == m.shortcuts["menu"] || key == "ctrl+q"):
		// Repeat the prefix to send it literally. Ctrl+Q can resume output.
		m.shell.sendKey(msg)
		return nil
	case key == "m" && m.focus == FocusTerm && m.hasMOTDShortcut():
		m.focus = FocusMOTD
		m.motd.offset = 0
		return nil
	case key == m.shortcuts["history"] && m.focus == FocusTerm && m.shell != nil && !m.shell.screen.IsAltScreen():
		m.scroll = min(m.shell.screen.ScrollbackLen(), max(1, m.rects().Term.H-1))
		if m.scroll > 0 {
			m.focus = FocusHistory
		}
		return nil
	case m.rects().Narrow:
		return nil
	}
	m.handleLayoutKey(key)
	return nil
}

func (m *Model) handleLayoutKey(key string) {
	if kind, ok := m.panelShortcut(key); ok {
		m.togglePanel(kind)
		return
	}
	switch key {
	case "left", "up":
		m.focus = FocusPrefix
		m.menuPanel--
		if m.menuPanel < PanelFiles {
			m.menuPanel = PanelCmds
		}
	case "right", "down":
		m.focus = FocusPrefix
		m.menuPanel++
		if m.menuPanel > PanelCmds {
			m.menuPanel = PanelFiles
		}
	case "enter":
		m.togglePanel(m.menuPanel)
	case m.shortcuts["right"], m.shortcuts["bottom"], m.shortcuts["stacked"], m.shortcuts["reset"]:
		m.setLayout(key)
	case m.shortcuts["hide"]:
		m.toggleZen()
	case m.shortcuts["close"]:
		if !m.zen && m.activePanel != 0 {
			m.closePanel(m.activePanel)
		}
	case m.shortcuts["density"]:
		m.density = (m.density + 1) % 4
	case m.shortcuts["focus"]:
		m.toggleFocus()
	}
}

func (m *Model) handlePanelKey(key string) {
	if kind, ok := m.panelShortcut(key); ok {
		if m.panelOnly && (kind >= PanelPorts) != (m.bottom != 0) {
			return
		}
		m.openPanel(kind)
		return
	}
	if m.panelOnly {
		// A native split has no shell to focus and must keep a panel visible.
		switch key {
		case "esc", "ctrl+c", m.shortcuts["close"]:
			return
		case "left":
			key = "shift+tab"
		case "right":
			key = "tab"
		}
	}
	switch key {
	case "esc", "ctrl+c":
		m.focus = FocusTerm
	case m.shortcuts["close"]:
		m.closePanel(m.activePanel)
	case "tab":
		m.nextPanel(1)
	case "shift+tab":
		m.nextPanel(-1)
	case "j", "down", "k", "up", "g", "G":
		kind := m.activePanel
		last := m.rowCount(kind) - 1
		if last < 0 {
			return
		}
		switch key {
		case "j", "down":
			m.selectedRow[kind] = min(m.selectedRow[kind]+1, last)
		case "k", "up":
			m.selectedRow[kind] = max(m.selectedRow[kind]-1, 0)
		case "g":
			m.selectedRow[kind] = 0
		case "G":
			m.selectedRow[kind] = last
		}
	}
}

func (m *Model) setNotice(text string) tea.Cmd {
	m.notice = text
	m.noticeID++
	id := m.noticeID
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return clearNoticeMsg(id) })
}

// appendQuery extends a filter or search term, refusing control characters.
func appendQuery(query, text string) (string, bool) {
	if utf8.RuneCountInString(query)+utf8.RuneCountInString(text) > 64 {
		return query, false
	}
	for _, r := range text {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return query, false
		}
	}
	return query + text, true
}

func (m *Model) handlePanelFilterKey(msg tea.KeyPressMsg) {
	kind := m.activePanel
	key := msg.String()
	switch key {
	case "esc", "ctrl+c":
		m.panelFilters[kind] = ""
		m.filterActive = false
		m.clampSelection(kind)
	case "enter":
		m.filterActive = false
		m.clampSelection(kind)
	case "backspace":
		f := m.panelFilters[kind]
		if _, size := utf8.DecodeLastRuneInString(f); size > 0 {
			m.panelFilters[kind] = f[:len(f)-size]
		}
		m.selectedRow[kind] = 0
	case "up":
		if m.selectedRow[kind] > 0 {
			m.selectedRow[kind]--
		}
	case "down":
		if last := m.rowCount(kind) - 1; last >= 0 {
			m.selectedRow[kind] = min(m.selectedRow[kind]+1, last)
		}
	default:
		if msg.Text == "" || msg.Mod&(tea.ModCtrl|tea.ModAlt|tea.ModMeta|tea.ModSuper) != 0 {
			return
		}
		if query, ok := appendQuery(m.panelFilters[kind], msg.Text); ok {
			m.panelFilters[kind] = query
			m.selectedRow[kind] = 0
		}
	}
}

func (m *Model) handlePanelAction(key string) (tea.Cmd, bool) {
	if _, ok := m.panelShortcut(key); ok || key == m.shortcuts["close"] {
		return nil, false
	}
	kind := m.activePanel
	switch key {
	case "/":
		if !m.filterablePanel(kind) {
			return nil, false
		}
		if kind == PanelFiles && m.directory.path == "" {
			return nil, true
		}
		if kind == PanelPorts && m.ports.unavailable {
			return nil, true
		}
		m.filterActive = true
		return nil, true
	case "backspace", "h", "left":
		if kind != PanelFiles || m.readOnly() {
			return nil, false
		}
		return m.browseParent(), true
	case ".":
		if kind != PanelFiles {
			return nil, false
		}
		m.hideDotfiles = !m.hideDotfiles
		m.clampSelection(PanelFiles)
		return nil, true
	case "c":
		switch kind {
		case PanelFiles:
			files := m.visibleFiles()
			i := m.selectedRow[PanelFiles]
			if i < 0 || i >= len(files) {
				return nil, true
			}
			full, ok := m.selectedFilePath(files[i])
			if !ok {
				return m.setNotice("Cannot copy path"), true
			}
			return tea.Batch(tea.SetClipboard(full), m.setNotice("Copied path")), true
		case PanelPorts:
			rows := m.visiblePorts()
			i := m.selectedRow[PanelPorts]
			if i < 0 || i >= len(rows) {
				return nil, true
			}
			return tea.Batch(tea.SetClipboard(rows[i].local.String()), m.setNotice("Copied endpoint")), true
		case PanelDisk:
			if i := m.selectedRow[PanelDisk]; i >= 0 && i < len(m.directory.mounts) {
				path := m.directory.mounts[i].rawMount
				if path != "" && !strings.ContainsAny(path, "\x00\r\n") {
					return tea.Batch(tea.SetClipboard(path), m.setNotice("Copied mount")), true
				}
			} else if m.directory.rawPath != "" && !strings.ContainsAny(m.directory.rawPath, "\x00\r\n") {
				return tea.Batch(tea.SetClipboard(m.directory.rawPath), m.setNotice("Copied path")), true
			}
			return nil, true
		case PanelCmds:
			cmds := m.visibleCommands()
			i := m.selectedRow[PanelCmds]
			if i < 0 || i >= len(cmds) {
				return nil, true
			}
			return tea.Batch(tea.SetClipboard(cmds[i].cmd), m.setNotice("Copied command")), true
		}
	case "i":
		if kind != PanelFiles {
			return nil, false
		}
		if m.readOnly() || m.shell == nil || m.shell.screen.IsAltScreen() {
			return nil, true
		}
		files := m.visibleFiles()
		i := m.selectedRow[PanelFiles]
		if i < 0 || i >= len(files) {
			return nil, true
		}
		name := selectedEntryName(files[i])
		if m.browsing != "" {
			// A bare name only works in the shell's own directory.
			full, _ := m.selectedFilePath(files[i])
			name = full + strings.Repeat("/", len(name)-len(strings.TrimRight(name, "/")))
		}
		quoted, ok := shellQuote(name)
		if !ok {
			return m.setNotice("Cannot insert name"), true
		}
		m.shell.screen.SendText(quoted)
		m.focus = FocusTerm
		return nil, true
	}
	return nil, false
}

func selectedEntryName(row fileRow) string {
	name := row.rawName
	if name == "" {
		name = strings.TrimSuffix(row.name, "/")
	}
	if row.dir && name != "" && !strings.HasSuffix(name, "/") {
		name += "/"
	}
	return name
}

func (m Model) selectedFilePath(row fileRow) (string, bool) {
	name := row.rawName
	if name == "" {
		name = strings.TrimSuffix(row.name, "/")
	}
	if name == "" {
		return "", false
	}
	base := m.directory.rawPath
	if base == "" {
		base = m.directory.path
	}
	full := name
	if base != "" {
		full = filepath.Join(base, name)
	}
	if strings.ContainsAny(full, "\x00\r\n") {
		return "", false
	}
	return full, true
}

func shellQuote(name string) (string, bool) {
	if name == "" {
		return "", false
	}
	if name[0] == '-' {
		name = "./" + name // never let a file name act as an option
	}
	safe := true
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "", false
		}
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			strings.ContainsRune("._/@:+,-", r)) {
			safe = false
		}
	}
	if safe {
		return name, true
	}
	return "'" + strings.ReplaceAll(name, "'", `'\''`) + "'", true
}

func (m *Model) clearHistorySearch() {
	m.historySearch = ""
	m.historySearchActive = false
	m.historyMatches = nil
	m.historyMatchIdx = -1
}

func (m *Model) handleHistorySearchKey(msg tea.KeyPressMsg) {
	key := msg.String()
	switch key {
	case "esc", "ctrl+c":
		m.clearHistorySearch()
		if m.scroll == 0 { // the match was on the live screen
			m.focus = FocusTerm
		}
	case "enter":
		m.historySearchActive = false
	case "backspace":
		if _, size := utf8.DecodeLastRuneInString(m.historySearch); size > 0 {
			m.historySearch = m.historySearch[:len(m.historySearch)-size]
		}
		m.updateHistoryMatches()
	default:
		if msg.Text == "" || msg.Mod&(tea.ModCtrl|tea.ModAlt|tea.ModMeta|tea.ModSuper) != 0 {
			return
		}
		if query, ok := appendQuery(m.historySearch, msg.Text); ok {
			m.historySearch = query
			m.updateHistoryMatches()
		}
	}
}

func (m *Model) updateHistoryMatches() {
	m.historyMatches = nil
	m.historyMatchIdx = -1
	if m.shell == nil || m.historySearch == "" {
		return
	}
	needle := strings.ToLower(m.historySearch)
	for i := range m.shell.lineCount() {
		if len(matchingCells(m.shell.line(i), needle)) > 0 {
			m.historyMatches = append(m.historyMatches, i)
		}
	}
	if len(m.historyMatches) > 0 {
		// Jump to the most recent match first.
		m.historyMatchIdx = len(m.historyMatches) - 1
		m.scrollToHistoryLine(m.historyMatches[m.historyMatchIdx])
	}
}

func (m *Model) jumpHistoryMatch(delta int) {
	if m.historySearch == "" || m.shell == nil {
		return
	}
	// Output may have arrived since the last search. Continue from the same row.
	row := -1
	if m.historyMatchIdx >= 0 {
		row = m.historyMatches[m.historyMatchIdx]
	}
	m.updateHistoryMatches()
	n := len(m.historyMatches)
	if n == 0 || row < 0 {
		return
	}
	i, found := slices.BinarySearch(m.historyMatches, row)
	if !found && delta > 0 {
		i-- // the next newer match has already moved into this position
	}
	m.historyMatchIdx = (i + delta + n) % n
	m.scrollToHistoryLine(m.historyMatches[m.historyMatchIdx])
}

// Rows on the live screen need no scrolling.
func (m *Model) scrollToHistoryLine(row int) {
	m.scroll = max(0, m.shell.screen.ScrollbackLen()-row)
}
