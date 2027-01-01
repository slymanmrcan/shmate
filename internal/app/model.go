package app

import (
	"os"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/slymanmrcan/shmate/internal/ui"
)

// Only the interactive mode owns a shell. Production is always read-only.
type Mode int

const (
	ModeInteractive Mode = iota
	ModeSafe
	ModeProduction
)

// FocusMode routes keys to the terminal, a visible panel or an inline prompt.
type FocusMode int

const (
	FocusTerm        FocusMode = iota // Terminal or read-only overview
	FocusPrefix                       // Waiting for a menu shortcut
	FocusPanel                        // Single-key ergonomic panel navigation
	FocusQuitConfirm                  // Inline bottom-bar [y/N] quit confirmation
	FocusHistory                      // Read-only terminal scrollback
	FocusMOTD                         // Cached SSH login notice
	FocusOutput                       // Frozen visible screen for copying
)

// Model is the root Bubble Tea model for shmate.
type Model struct {
	width  int
	height int

	Mode Mode

	panelLayout
	panelOnly           bool
	panelShellPID       int // login shell to follow in a separate, read-only terminal
	startup             panelLayout
	shortcuts           map[string]string
	directShortcuts     map[string]string
	ctrlDigits          bool
	foregroundJob       bool
	mouse               *bool // nil lets the terminal handle selection while the shell has focus
	confirmQuit         bool
	zen                 bool
	focus               FocusMode
	returnFocus         FocusMode // destination before a prefix or confirmation
	menuPanel           PanelKind
	activePanel         PanelKind
	density             Density
	scroll              int    // rows above live output
	historySearch       string // active scrollback search term
	historySearchActive bool
	historyMatches      []int // matching rows, counting from the oldest scrollback line
	historyMatchIdx     int
	outputText          string // frozen visible screen in plain copy mode

	// Per-panel cursor state for selectable lists
	selectedRow       map[PanelKind]int
	directory         directoryInfo
	browsing          string // directory opened in Files, or empty to follow the shell
	browseSelect      string // entry to select after opening the parent directory
	panelFilters      [len(panelNames)]string
	filterActive      bool
	hideDotfiles      bool
	notice            string
	noticeID          int
	dirLoading        bool
	dirRefreshPending bool
	preview           *textPreview
	motd              textPreview
	previewLoading    bool
	system            systemInfo
	sysLoading        bool
	cpuHistory        []int
	ramHistory        []int
	ports             portsInfo
	portsLoading      bool
	pendingTicks      panelSet

	host  string
	ssh   bool
	shell *shellSession
	Err   error

	theme          ui.Theme
	colors         colorprofile.Profile
	darkBackground bool
}

// NewModel opens three panels with input in the shell.
func NewModel() Model {
	host, _ := os.Hostname()
	if host == "" {
		host = "localhost"
	}
	startup := panelLayout{filesOpen: true, systemOpen: true, bottom: PanelPorts}
	return Model{
		system:          systemInfo{cpu: -1, ram: -1},
		width:           120,
		height:          36,
		panelLayout:     startup,
		startup:         startup,
		shortcuts:       defaultShortcuts(),
		directShortcuts: defaultDirectShortcuts(),
		confirmQuit:     true,
		focus:           FocusTerm,
		activePanel:     PanelFiles,
		density:         DensityAuto,
		selectedRow:     map[PanelKind]int{PanelFiles: 0, PanelPorts: 0, PanelDisk: 0, PanelCmds: 0},
		host:            displayText(host),
		ssh:             os.Getenv("SSH_TTY") != "" && os.Getenv("SSH_CONNECTION") != "",
		theme:           ui.DefaultTheme(colorprofile.Unknown, true),
		darkBackground:  true,
	}
}

// SetPanelView configures a read-only split after loading the user's settings.
// The caller owns the login shell. No PTY is created for these panels.
func (m *Model) SetPanelView(side string, shellPID int) {
	m.Mode = ModeSafe
	m.panelOnly, m.panelShellPID = true, shellPID
	m.focus = FocusPanel
	if side == "bottom" {
		m.panelLayout = panelLayout{bottom: m.startup.bottom}
		if m.bottom == 0 {
			m.bottom = PanelPorts
		}
		m.activePanel = m.bottom
		return
	}
	m.panelLayout = panelLayout{filesOpen: true, systemOpen: true}
	m.activePanel = PanelFiles
}

func (m Model) readOnly() bool { return m.Mode != ModeInteractive }

// Mouse reporting takes over the entire terminal, including drags over the
// shell. By default only capture it while using the dashboard controls.
func (m Model) capturesMouse() bool {
	if m.focus == FocusOutput || m.rects().Narrow {
		return false
	}
	if m.mouse != nil {
		return *m.mouse
	}
	return m.readOnly() || m.focus == FocusPrefix || m.focus == FocusPanel || m.focus == FocusQuitConfirm
}

// The menu changes the controls but keeps the underlying pane visible.
func (m Model) bodyFocus() FocusMode {
	if m.focus == FocusPrefix {
		return m.returnFocus
	}
	return m.focus
}

func (m Model) Init() tea.Cmd {
	if m.readOnly() {
		return func() tea.Msg { return refreshPanelsMsg{} }
	}
	if m.shell != nil {
		return tea.Batch(m.shell.read, func() tea.Msg { return refreshPanelsMsg{} })
	}
	return nil
}

func (m Model) rects() LayoutRects {
	if m.panelOnly {
		w, h := max(1, m.width), max(1, m.height)
		if m.bottom != 0 {
			return LayoutRects{Bottom: Rect{w, h}}
		}
		// System has a fixed list of metrics. Give extra rows to Files.
		system := min(12, h/2)
		return LayoutRects{Files: Rect{w, h - system}, System: Rect{w, system}}
	}
	return ComputeLayout(m.width, m.height, !m.zen && m.filesOpen, !m.zen && m.systemOpen, !m.zen && m.bottom != 0)
}

type refreshPanelsMsg struct{}
type afterEnterMsg struct{}
type clearNoticeMsg int

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	previousPanels := m.visiblePanels()
	switch msg := msg.(type) {
	case tea.KeyboardEnhancementsMsg:
		m.ctrlDigits = len(m.directShortcuts) > 0 && msg.SupportsKeyDisambiguation()
		return m, nil
	case tea.ColorProfileMsg:
		m.colors = msg.Profile
		m.theme = ui.DefaultTheme(m.colors, m.darkBackground)
		if m.colors >= colorprofile.ANSI256 {
			return m, tea.RequestBackgroundColor
		}
		return m, nil
	case tea.BackgroundColorMsg:
		m.darkBackground = msg.IsDark()
		m.theme = ui.DefaultTheme(m.colors, m.darkBackground)
		return m, nil
	case refreshPanelsMsg:
		cmd = m.refreshPanels(panelSet{})
		return m, cmd
	case panelTick:
		cmd = m.pollPanel(PanelKind(msg))
		return m, cmd
	case afterEnterMsg:
		m.foregroundJob = m.shell.hasForegroundJob()
		cmd = m.refreshDirectory()
		return m, cmd
	case clearNoticeMsg:
		if int(msg) == m.noticeID {
			m.notice = ""
		}
		return m, nil
	case systemInfo:
		if !previousPanels[PanelSys] {
			m.sysLoading = false
			return m, nil
		}
		if msg.total > 0 {
			msg.cpu = msg.cpuUsage(m.system)
		}
		m.cpuHistory = appendSample(m.cpuHistory, msg.cpu)
		m.ramHistory = appendSample(m.ramHistory, msg.ram)
		m.system, m.sysLoading = msg, false
		return m, nil
	case portsInfo:
		oldRows := m.visiblePorts()
		sel := m.selectedRow[PanelPorts]
		var selected portRow
		hasSelected := sel >= 0 && sel < len(oldRows)
		if hasSelected {
			selected = oldRows[sel]
		}
		m.ports, m.portsLoading = msg, false
		newRows := m.visiblePorts()
		if hasSelected {
			if i := slices.Index(newRows, selected); i >= 0 {
				sel = i
			}
		}
		m.selectedRow[PanelPorts] = min(sel, max(0, len(newRows)-1))
		return m, nil
	case directoryInfo:
		m.dirLoading = false
		m.updateDirectory(msg)
		if m.dirRefreshPending {
			m.dirRefreshPending = false
			cmd = m.refreshDirectory()
		}
		return m, cmd
	case previewLoaded:
		m.previewLoading = false
		if m.preview == msg.request && m.preview != nil {
			m.preview.text, m.preview.notice = msg.text, msg.notice
			m.preview.limited = msg.limited
			m.preview.wrap(m.rects().previewArea())
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case shellOutput:
		if len(msg.data) != 0 {
			m.foregroundJob = m.shell.hasForegroundJob()
			before := m.shell.screen.ScrollbackLen()
			if _, err := m.shell.screen.Write(msg.data); err != nil {
				m.Err = err
				return m, tea.Quit
			}
			if searching := m.historySearch != "" || m.historySearchActive; m.scroll > 0 || searching {
				if m.scroll > 0 {
					m.scroll = max(0, m.scroll+m.shell.screen.ScrollbackLen()-before)
				}
				if m.scroll == 0 && !searching || m.shell.screen.IsAltScreen() {
					m.scroll = 0
					m.clearHistorySearch()
					if m.focus == FocusHistory {
						m.focus = FocusTerm
					} else {
						m.returnFocus = FocusTerm
					}
				}
			}
		}
		if msg.err != nil {
			m.Err = shellReadError(msg.err)
			return m, tea.Quit
		}
		return m, m.shell.read
	case tea.KeyPressMsg:
		cmd = m.handleKey(msg)
	case tea.MouseClickMsg:
		cmd = m.handleClick(msg)
	case tea.MouseWheelMsg:
		m.handleWheel(msg)
	case tea.PasteMsg:
		if m.shell == nil {
			break // read-only modes ignore pasted input
		}
		switch {
		case m.focus == FocusTerm:
			m.shell.screen.Paste(msg.Content)
		case m.focus == FocusHistory && m.historySearchActive:
			if query, ok := appendQuery(m.historySearch, strings.TrimSpace(msg.Content)); ok {
				m.historySearch = query
				m.updateHistoryMatches()
			}
		case m.focus == FocusPanel && m.filterActive:
			if query, ok := appendQuery(m.panelFilters[m.activePanel], strings.TrimSpace(msg.Content)); ok {
				m.panelFilters[m.activePanel] = query
				m.selectedRow[m.activePanel] = 0
			}
		}
	}

	// Preserve panel choices across resizes without routing keys to hidden panes.
	rects := m.rects()
	if rects.Narrow || m.zen || m.activePanel == 0 {
		if m.returnFocus == FocusPanel {
			m.returnFocus = FocusTerm
		}
		if m.focus == FocusPanel {
			m.focus = FocusTerm
		}
	}
	// Canceling a menu or quit prompt should restore the open preview.
	panelFocused := m.focus == FocusPanel ||
		(m.focus == FocusPrefix || m.focus == FocusQuitConfirm) && m.returnFocus == FocusPanel
	if !panelFocused || m.activePanel != PanelFiles || rects.Files.W == 0 {
		m.preview = nil
	} else if m.preview != nil {
		m.preview.wrap(rects.previewArea())
	}
	if !panelFocused || !m.filterablePanel(m.activePanel) || !m.visiblePanels()[m.activePanel] {
		m.filterActive = false
	}
	if m.focus == FocusMOTD || (m.focus == FocusPrefix || m.focus == FocusQuitConfirm) && m.returnFocus == FocusMOTD {
		m.motd.wrap(rects.Term)
	}
	if m.shell != nil {
		if err := m.shell.resize(rects.Term); err != nil {
			m.Err = err
			return m, tea.Quit
		}
	}
	if (m.shell != nil || m.readOnly()) && m.visiblePanels() != previousPanels {
		if !m.visiblePanels()[PanelSys] {
			m.system = systemInfo{cpu: -1, ram: -1}
			m.cpuHistory, m.ramHistory = nil, nil
		}
		cmd = tea.Batch(cmd, m.refreshPanels(previousPanels))
	}
	return m, cmd
}
