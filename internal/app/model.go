package app

import (
	"os"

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
)

// Model is the root Bubble Tea model for shmate.
type Model struct {
	width  int
	height int

	Mode Mode

	panelLayout
	startup         panelLayout
	shortcuts       map[string]string
	directShortcuts map[string]string
	ctrlDigits      bool
	mouse           bool
	confirmQuit     bool
	zen             bool
	focus           FocusMode
	returnFocus     FocusMode // destination before a prefix or confirmation
	menuPanel       PanelKind
	activePanel     PanelKind
	density         Density
	scroll          int // rows above live output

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
	startup := panelLayout{filesOpen: true, systemOpen: true, bottom: defaultDrawer()}
	return Model{
		width:           120,
		height:          36,
		panelLayout:     startup,
		startup:         startup,
		shortcuts:       defaultShortcuts(),
		directShortcuts: defaultDirectShortcuts(),
		mouse:           true,
		confirmQuit:     true,
		focus:           FocusTerm,
		activePanel:     PanelFiles,
		density:         DensityAuto,
		selectedRow:     map[PanelKind]int{PanelFiles: 0, PanelPorts: 0, PanelCmds: 0},
		host:            displayText(host),
		theme:           ui.DefaultTheme(colorprofile.Unknown, true),
		darkBackground:  true,
	}
}

func (m Model) readOnly() bool { return m.Mode != ModeInteractive }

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
	return ComputeLayout(m.width, m.height, !m.zen && m.filesOpen, !m.zen && m.systemOpen, !m.zen && m.bottom != 0)
}

type refreshPanelsMsg struct{}
type refreshDirectoryMsg struct{}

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
			if m.scroll > 0 {
				m.scroll += m.shell.screen.ScrollbackLen() - before
				if m.scroll <= 0 || m.shell.screen.IsAltScreen() {
					m.scroll = 0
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
		m.handleClick(msg)
	case tea.PasteMsg:
		if m.focus == FocusTerm && m.shell != nil {
			m.shell.screen.Paste(msg.Content)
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
	if m.shell != nil {
		if err := m.shell.resize(rects.Term); err != nil {
			m.Err = err
			return m, tea.Quit
		}
	}
	if (m.shell != nil || m.readOnly()) && m.visiblePanels() != previousPanels {
		cmd = tea.Batch(cmd, m.refreshPanels(previousPanels))
	}
	return m, cmd
}
