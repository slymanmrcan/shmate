package app

import (
	"os"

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

// Model is the root Bubble Tea model for shmate.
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
	selectedRow       map[PanelKind]int
	directory         directoryInfo
	dirLoading        bool
	dirRefreshPending bool
	system            systemInfo
	sysLoading        bool
	ports             portsInfo
	portsLoading      bool

	host  string
	shell *shellSession
	Err   error

	theme  ui.Theme
	colors colorprofile.Profile
}

// NewModel initializes shmate in Pure Terminal mode (0 open splits).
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
	previousPanels := m.visiblePanels()
	switch msg := msg.(type) {
	case tea.ColorProfileMsg:
		m.colors = msg.Profile
		return m, nil
	case refreshDirectoryMsg:
		cmd = m.refreshDirectory()
		return m, cmd
	case systemInfo:
		m.system, m.sysLoading = msg, false
		return m, nil
	case portsInfo:
		m.ports, m.portsLoading = msg, false
		m.selectedRow[PanelPorts] = min(m.selectedRow[PanelPorts], max(0, len(msg.rows)-1))
		return m, nil
	case directoryInfo:
		m.dirLoading = false
		if m.directory.path != msg.path {
			m.selectedRow[PanelFiles] = 0
		}
		m.selectedRow[PanelFiles] = min(m.selectedRow[PanelFiles], max(0, len(msg.files)-1))
		m.directory = msg
		if m.dirRefreshPending {
			m.dirRefreshPending = false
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
		if m.visiblePanels() != previousPanels {
			cmd = tea.Batch(cmd, m.refreshPanels(previousPanels))
		}
	}
	return m, cmd
}
