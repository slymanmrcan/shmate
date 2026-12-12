package app

import (
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/slymanmrcan/shmate/internal/ui"
)

// FocusMode routes keys to the terminal, a visible panel or an inline prompt.
type FocusMode int

const (
	FocusTerm        FocusMode = iota // Interactive terminal
	FocusPrefix                       // Armed after ^G; awaiting single chord key
	FocusPanel                        // Single-key ergonomic panel navigation
	FocusPicker                       // Inline bottom-bar picker to add a tab
	FocusQuitConfirm                  // Inline bottom-bar [y/N] quit confirmation
	FocusHistory                      // Read-only terminal scrollback
)

// PaneTarget tracks which split pane is currently focused when FocusPanel is active.
type PaneTarget int

const (
	PanePrimary PaneTarget = iota
	PaneSecondary
)

// Model is the root Bubble Tea model for SMate.
type Model struct {
	width  int
	height int

	layout      LayoutMode
	prevLayout  LayoutMode // restored on ^G z exit
	zen         bool
	focus       FocusMode
	returnFocus FocusMode // destination before a prefix, picker or confirmation
	menuPanel   PanelKind // highlighted panel until Enter or a number confirms
	activePane  PaneTarget
	density     Density
	scroll      int // rows above live output

	primary   SplitPane
	secondary SplitPane

	// Per-panel cursor state for selectable lists
	selectedRow    map[PanelKind]int
	directory      directoryInfo
	loading        bool
	refreshPending bool

	host  string
	shell *shellSession
	Err   error

	theme  ui.Theme
	colors colorprofile.Profile
}

// NewModel initializes SMate in Pure Terminal mode (0 open splits).
func NewModel() Model {
	host, _ := os.Hostname()
	if host == "" {
		host = "localhost"
	}
	return Model{
		width:       120,
		height:      36,
		layout:      LayoutPure,
		prevLayout:  LayoutRight,
		focus:       FocusTerm,
		activePane:  PanePrimary,
		density:     DensityAuto,
		selectedRow: map[PanelKind]int{PanelFiles: 0, PanelPorts: 0, PanelCmds: 0},
		host:        displayText(host),
		theme:       ui.DefaultTheme(),
	}
}

func (m Model) Init() tea.Cmd {
	if m.shell != nil {
		return m.shell.read
	}
	return nil
}

func (m Model) rects() LayoutRects {
	layout := m.layout
	if m.zen {
		layout = LayoutPure
	}
	return ComputeLayout(m.width, m.height, layout, !m.primary.IsEmpty(), !m.secondary.IsEmpty())
}

type refreshDirectoryMsg struct{}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	wasFiles, wasDisk := m.directoryPanels()
	switch msg := msg.(type) {
	case tea.ColorProfileMsg:
		m.colors = msg.Profile
		return m, nil
	case refreshDirectoryMsg:
		cmd = m.refreshDirectory()
		return m, cmd
	case directoryInfo:
		m.loading = false
		if m.directory.path != msg.path {
			m.selectedRow[PanelFiles] = 0
		}
		m.selectedRow[PanelFiles] = min(m.selectedRow[PanelFiles], max(0, len(msg.files)-1))
		m.directory = msg
		if m.refreshPending {
			m.refreshPending = false
			cmd = m.refreshDirectory()
		}
		return m, cmd
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case shellOutput:
		if len(msg.data) != 0 {
			before := m.shell.screen.ScrollbackLen()
			if _, err := m.shell.screen.Write(msg.data); err != nil {
				m.Err = err
				return m, tea.Quit
			}
			if m.focus == FocusHistory {
				m.scroll += m.shell.screen.ScrollbackLen() - before
				if m.scroll <= 0 || m.shell.screen.IsAltScreen() {
					m.scroll, m.focus = 0, FocusTerm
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
	case tea.PasteMsg:
		if m.focus == FocusTerm && m.shell != nil {
			m.shell.screen.Paste(msg.Content)
		}
	}

	// Keep the requested layout for later resizes, but route keys only to visible panes.
	rects := m.rects()
	if rects.Effective == LayoutRight || rects.Effective == LayoutBottom {
		m.activePane = PanePrimary
	}
	if rects.Effective == LayoutPure {
		m.returnFocus = FocusTerm
		if m.focus == FocusPanel || (m.focus == FocusPicker && rects.Narrow) {
			m.focus = FocusTerm
		}
	}
	if m.shell != nil {
		if err := m.shell.resize(rects.Term); err != nil {
			m.Err = err
			return m, tea.Quit
		}
		files, disk := m.directoryPanels()
		if files && !wasFiles || disk && !wasDisk {
			cmd = m.refreshDirectory()
		}
	}
	return m, cmd
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if (m.focus == FocusPrefix || m.focus == FocusPicker) && !m.rects().Narrow {
		switch key {
		case "left", "up":
			m.menuPanel--
			if m.menuPanel < PanelFiles {
				m.menuPanel = PanelCmds
			}
			return nil
		case "right", "down":
			m.menuPanel++
			if m.menuPanel > PanelCmds {
				m.menuPanel = PanelFiles
			}
			return nil
		case "enter":
			m.focus = m.returnFocus
			m.openTabInActiveSplit(m.menuPanel)
			return nil
		}
	}
	switch m.focus {
	case FocusHistory:
		page := max(1, m.rects().Term.H-1)
		switch key {
		case "k", "up":
			m.scroll++
		case "j", "down":
			m.scroll--
		case "pgup", "b":
			m.scroll += page
		case "pgdown", "space":
			m.scroll -= page
		case "esc", "q", "ctrl+c":
			m.scroll = 0
		}
		m.scroll = min(m.scroll, m.shell.screen.ScrollbackLen())
		if m.scroll <= 0 {
			m.scroll, m.focus = 0, FocusTerm
		}
	case FocusQuitConfirm:
		if key == "y" || key == "Y" {
			return tea.Quit
		}
		m.focus = m.returnFocus
	case FocusPicker:
		if key == "esc" || key == "ctrl+c" {
			m.focus = m.returnFocus
		} else if kind, ok := panelShortcut(key); ok {
			m.focus = m.returnFocus
			m.openTabInActiveSplit(kind)
		}
	case FocusPrefix:
		// Consume the prefix even when a command leaves the destination unchanged.
		m.focus = m.returnFocus
		if key == "r" {
			return m.refreshDirectory()
		}
		if key == "ctrl+g" && m.shell != nil {
			m.shell.screen.SendText("\x07")
		} else {
			m.handlePrefixKey(key)
		}
	case FocusTerm, FocusPanel:
		switch {
		case key == "ctrl+g":
			m.openMenu(FocusPrefix)
		case m.focus == FocusPanel:
			if key == "r" {
				return m.refreshDirectory()
			}
			if key == "q" || key == "ctrl+c" {
				m.returnFocus, m.focus = FocusPanel, FocusQuitConfirm
			} else {
				m.handlePanelKey(key)
			}
		case m.shell != nil:
			m.shell.sendKey(msg)
			if msg.Code == tea.KeyEnter && !m.shell.screen.IsAltScreen() {
				if files, disk := m.directoryPanels(); files || disk {
					// Allow the shell to finish a directory change first.
					return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return refreshDirectoryMsg{} })
				}
			}
		}
	}
	return nil
}

func (m *Model) openMenu(focus FocusMode) {
	m.returnFocus, m.focus = m.focus, focus
	m.menuPanel = PanelFiles
	if kind, ok := m.currentSplit().Active(); ok {
		m.menuPanel = kind
	}
}

func panelShortcut(key string) (PanelKind, bool) {
	if len(key) == 1 && key[0] >= '1' && key[0] <= '5' {
		return PanelKind(key[0] - '0'), true
	}
	return 0, false
}

func (m *Model) handlePrefixKey(key string) {
	if key == "q" {
		m.focus = FocusQuitConfirm
		return
	}
	rects := m.rects()
	if key == "[" && m.focus == FocusTerm && m.shell != nil && !m.shell.screen.IsAltScreen() {
		m.scroll = min(m.shell.screen.ScrollbackLen(), max(1, rects.Term.H-1))
		if m.scroll > 0 {
			m.focus = FocusHistory
		}
		return
	}
	if rects.Narrow {
		return
	}
	if kind, ok := panelShortcut(key); ok {
		m.openTabInActiveSplit(kind)
		return
	}
	switch key {
	case "+", "a":
		m.openMenu(FocusPicker)
	case "v":
		m.setSplitLayout(LayoutRight)
	case "h":
		m.setSplitLayout(LayoutBottom)
	case "s":
		m.toggleDualSplit()
	case "z":
		m.toggleZen()
	case "x":
		if rects.Effective != LayoutPure {
			m.closeActiveTab()
		}
	case "d":
		m.density = (m.density + 1) % 4
	case "tab":
		if m.focus == FocusPanel {
			m.focus = FocusTerm
		} else if rects.Effective != LayoutPure {
			m.focus = FocusPanel
		}
	}
}

func (m *Model) handlePanelKey(key string) {
	pane := m.currentSplit()
	if kind, ok := panelShortcut(key); ok {
		pane.OpenOrFocus(kind)
		return
	}
	switch key {
	case "esc":
		m.focus = FocusTerm
	case "+", "a":
		m.openMenu(FocusPicker)
	case "x":
		m.closeActiveTab()
	case "tab":
		if m.rects().Effective != LayoutDual {
			pane.NextTab()
		} else if m.activePane == PanePrimary {
			m.activePane = PaneSecondary
		} else {
			m.activePane = PanePrimary
		}
	case "shift+tab", "[":
		pane.PrevTab()
	case "]":
		pane.NextTab()
	case "j", "down", "k", "up", "g", "G":
		kind, _ := pane.Active()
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

func (m *Model) currentSplit() *SplitPane {
	if m.activePane == PaneSecondary && m.rects().Effective == LayoutDual {
		return &m.secondary
	}
	return &m.primary
}

func (m *Model) openTabInActiveSplit(kind PanelKind) {
	m.zen = false
	if m.layout == LayoutPure {
		if m.prevLayout == LayoutPure {
			m.prevLayout = LayoutRight
		}
		m.layout = m.prevLayout
	}
	pane := m.currentSplit()
	pane.OpenOrFocus(kind)
}

func (m *Model) setSplitLayout(mode LayoutMode) {
	m.zen = false
	if m.primary.IsEmpty() {
		m.primary.OpenOrFocus(PanelFiles)
	}
	m.layout = mode
	m.prevLayout = mode
	m.activePane = PanePrimary
}

func (m *Model) toggleDualSplit() {
	if m.layout == LayoutDual || m.width < dualMinCols {
		m.setSplitLayout(LayoutRight)
		return
	}
	m.zen = false
	if m.primary.IsEmpty() {
		m.primary.OpenOrFocus(PanelFiles)
	}
	if m.secondary.IsEmpty() {
		// Pick a sensible complementary second pane.
		second := PanelSys
		if active, ok := m.primary.Active(); ok && active == PanelSys {
			second = PanelFiles
		}
		m.secondary.OpenOrFocus(second)
	}
	m.layout = LayoutDual
	m.prevLayout = LayoutDual
	m.activePane = PaneSecondary
}

func (m *Model) toggleZen() {
	if m.zen || m.layout == LayoutPure {
		if !m.primary.IsEmpty() {
			m.zen = false
			if m.prevLayout == LayoutPure {
				m.prevLayout = LayoutRight
			}
			m.layout = m.prevLayout
		}
		m.focus = FocusTerm
		return
	}
	m.prevLayout = m.layout
	m.zen = true
	m.focus = FocusTerm
}

func (m *Model) closeActiveTab() {
	if m.layout == LayoutDual && m.activePane == PaneSecondary {
		if m.secondary.CloseActive() {
			m.layout = LayoutRight
			m.prevLayout = LayoutRight
			m.activePane = PanePrimary
		}
		return
	}

	if m.primary.CloseActive() {
		if m.layout == LayoutDual && !m.secondary.IsEmpty() {
			// Promote secondary split into primary cleanly.
			m.primary = m.secondary
			m.secondary = SplitPane{}
			m.layout = LayoutRight
			m.prevLayout = LayoutRight
			m.activePane = PanePrimary
			return
		}
		m.layout = LayoutPure
		m.zen = false
		m.focus = FocusTerm
	}
}
