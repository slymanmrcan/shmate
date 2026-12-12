package app

import (
	"net/netip"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func press(m Model, keys ...string) Model {
	for _, key := range keys {
		msg := tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
		switch key {
		case "^G", "^O":
			msg = tea.KeyPressMsg{Code: rune(key[1] - 'A' + 'a'), Mod: tea.ModCtrl}
		case "Shift+Tab":
			msg = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
		case "Tab":
			msg = tea.KeyPressMsg{Code: tea.KeyTab}
		case "Left":
			msg = tea.KeyPressMsg{Code: tea.KeyLeft}
		case "Right":
			msg = tea.KeyPressMsg{Code: tea.KeyRight}
		case "Enter":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "Esc":
			msg = tea.KeyPressMsg{Code: tea.KeyEsc}
		}
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	return m
}

func resize(m Model, w, h int) Model {
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(Model)
}

func modelWithFiles() Model {
	m := NewModel()
	m.directory = directoryInfo{path: "/test", files: []fileRow{
		{name: "conf.d/", perm: "rwxr-xr-x", owner: "1001", dir: true},
		{name: "sites/"}, {name: "ssl/"}, {name: "nginx.conf"},
		{name: "mime.types"}, {name: "fastcgi_params"}, {name: "proxy_params"},
	}}
	return m
}

func fixturePorts() portsInfo {
	return portsInfo{rows: []portRow{
		{"tcp", netip.MustParseAddrPort("0.0.0.0:22")},
		{"tcp", netip.MustParseAddrPort("127.0.0.1:5432")},
	}}
}

func TestDefaultPanesAndShortcuts(t *testing.T) {
	m := NewModel()
	drawer := PanelDisk
	if runtime.GOOS == "linux" {
		drawer = PanelPorts
	}
	want := panelSet{PanelFiles: true, PanelSys: true}
	want[drawer] = true
	if m.focus != FocusTerm || m.visiblePanels() != want || m.bottom != drawer {
		t.Fatalf("startup panels %v, focus %d", m.visiblePanels(), m.focus)
	}
	closed := press(m, "^G", "1")
	if closed.filesOpen || closed.rects().System.H != 33 || closed.bottom != drawer || closed.focus != FocusTerm {
		t.Error("Ctrl+G 1 failed to close only Files")
	}
	if reopened := press(closed, "^G", "1"); reopened.visiblePanels() != want || reopened.focus != FocusTerm {
		t.Error("Ctrl+G 1 did not restore Files without stealing focus")
	}
	m = press(m, "^G", "5", "^G", "4", "^G", "3")
	if m.bottom != PanelPorts || !m.filesOpen || !m.systemOpen || m.focus != FocusTerm {
		t.Fatal("switching bottom content should keep the other panes and shell input")
	}
	m = press(m, "^G", "3")
	if m.bottom != 0 || m.rects().Term.H != 33 {
		t.Fatal("closing Ports must reclaim the drawer without revealing earlier panels")
	}
	m = press(m, "^G", "2", "^G", "1")
	if m.visiblePanels() != (panelSet{}) || m.focus != FocusTerm || m.rects().Term != (Rect{120, 33}) {
		t.Fatal("closing the last panel should return the full body to the terminal")
	}
	m = press(m, "^G", "0")
	if m.visiblePanels() != want || m.focus != FocusTerm {
		t.Fatal("reset should restore the startup layout")
	}
}

func TestPrefixFocus(t *testing.T) {
	for _, origin := range []FocusMode{FocusPanel, FocusTerm} {
		m := NewModel()
		if origin == FocusPanel {
			m = press(m, "^G", "Tab")
		}
		for _, keys := range [][]string{{"^G", "Esc"}, {"^G", "?"}, {"^G", "d"}} {
			if got := press(m, keys...).focus; got != origin {
				t.Errorf("%v changed focus from %d to %d", keys, origin, got)
			}
		}
		switched := press(m, "^G", "Tab")
		if switched.focus == origin || press(switched, "^G", "Tab").focus != origin {
			t.Errorf("focus did not toggle from %d and back", origin)
		}
		m = press(m, "^G", "x")
		if m.focus != origin || m.filesOpen || m.activePanel != PanelSys {
			t.Errorf("closing Files left focus %d and panel %v", m.focus, m.activePanel)
		}
		m = press(m, "^G", "x", "^G", "x")
		if m.focus != FocusTerm || m.activePanel != 0 {
			t.Error("closing the last panel must restore the terminal")
		}
	}
}

func TestQuitWithoutConfirmation(t *testing.T) {
	term := NewModel()
	panel := press(term, "^G", "Tab")
	for _, m := range []Model{press(term, "^G"), press(panel, "^G"), panel, press(resize(term, 40, 15), "^G")} {
		next, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
		if cmd == nil || cmd() != tea.Quit() || next.(Model).focus == FocusQuitConfirm {
			t.Errorf("q should quit immediately from focus %d", m.focus)
		}
	}
	next, cmd := panel.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd != nil || next.(Model).focus != FocusTerm {
		t.Fatal("Ctrl+C in a panel must return to the shell without quitting")
	}
}

func TestOptionalQuitConfirmation(t *testing.T) {
	for _, origin := range []Model{NewModel(), press(NewModel(), "^G", "Tab", "Tab"), press(NewModel(), "^G", "z"), resize(NewModel(), 40, 15)} {
		origin.confirmQuit = true
		m := press(origin, "^G", "q")
		if m.focus != FocusQuitConfirm || m.rects() != origin.rects() {
			t.Fatal("expected confirmation without resizing")
		}
		for _, key := range []tea.KeyPressMsg{
			{Code: tea.KeyEnter}, {Code: tea.KeyEsc}, {Code: 'n', Text: "n"},
			{Code: 'y', Text: "y", IsRepeat: true}, {Code: 'c', Mod: tea.ModCtrl},
		} {
			next, cmd := m.Update(key)
			got := next.(Model)
			if cmd != nil || got.focus != origin.focus || got.activePanel != origin.activePanel {
				t.Errorf("%v should cancel and restore focus", key)
			}
		}
		for _, yes := range "yY" {
			_, cmd := m.Update(tea.KeyPressMsg{Code: yes, Text: string(yes)})
			if cmd == nil || cmd() != tea.Quit() {
				t.Errorf("confirmation with %c should quit", yes)
			}
		}
	}
}

func TestQuitWhileResizing(t *testing.T) {
	m := press(NewModel(), "^G", "Tab")
	m.confirmQuit = true
	m = press(m, "^G", "q")
	if m.focus != FocusQuitConfirm || m.returnFocus != FocusPanel {
		t.Fatal("the quit prompt must preserve the return destination")
	}
	m = resize(m, 20, 10)
	bar := ansi.Strip(m.renderStatusBar(m.rects()))
	if !strings.Contains(bar, "Quit?") || !strings.Contains(bar, "Y Yes") || !strings.Contains(bar, "Esc No") {
		t.Fatalf("missing narrow exit controls: %q", bar)
	}
	m = press(m, "Esc")
	if m.focus != FocusTerm || !strings.Contains(ansi.Strip(m.View().Content), "Ctrl+G q Quit") {
		t.Fatal("cancel after resize should return to the visible terminal")
	}
}

func TestPanelFocusAndResize(t *testing.T) {
	m := press(modelWithFiles(), "^G", "Tab", "Tab")
	if m.focus != FocusPanel || m.activePanel != PanelSys {
		t.Fatal("Tab should move to System")
	}
	m = press(m, "Tab")
	if m.activePanel != m.bottom || press(m, "Shift+Tab").activePanel != PanelSys {
		t.Fatal("the drawer should be reachable in both directions")
	}
	m = press(m, "^G", "2", "Tab", "j")
	if m.activePanel != PanelFiles || m.selectedRow[PanelFiles] != 1 {
		t.Fatal("navigation must skip closed panels")
	}
	m = resize(press(m, "^G"), 79, 24)
	m = press(m, "Tab", "j", "^G", "x", "^G", "2")
	if m.focus != FocusTerm || m.selectedRow[PanelFiles] != 1 || !m.filesOpen || m.systemOpen {
		t.Fatal("narrow terminal must leave hidden panels untouched")
	}
	m = resize(m, 160, 45)
	if m.focus != FocusTerm || m.systemOpen || !m.visiblePanels()[PanelFiles] || !m.visiblePanels()[m.bottom] {
		t.Fatal("resize should restore only open panels without stealing focus")
	}
	m = press(m, "^G", "Tab", "x")
	if m.activePanel != m.bottom || m.focus != FocusPanel || m.rects().Bottom.W != 160 {
		t.Fatal("closing the last right panel should focus and widen the drawer")
	}
	m = press(m, "x")
	if m.focus != FocusTerm || m.activePanel != 0 {
		t.Fatal("closing the final panel should return input to the shell")
	}
}

func TestZenPreservesClosedPanels(t *testing.T) {
	m := press(NewModel(), "^G", "1", "^G", "Tab", "^G", "z", "^G", "x", "^G", "Tab")
	if !m.zen || m.focus != FocusTerm || m.visiblePanels() != (panelSet{}) {
		t.Fatal("Zen must hide and protect the active panel")
	}
	m = press(m, "^G", "z")
	if m.zen || m.focus != FocusTerm || m.filesOpen || !m.visiblePanels()[PanelSys] {
		t.Error("Zen must only restore panels that were open")
	}
	m = press(m, "^G", "z", "^G", "5")
	if m.zen || m.filesOpen || m.bottom != PanelCmds || !m.systemOpen {
		t.Error("directly opening Commands should leave Zen and honor closed panels")
	}
}

func TestListBoundsAndScrolling(t *testing.T) {
	for _, test := range []struct{ key, first, last string }{
		{"1", "conf.d/", "proxy_params"},
		{"3", "0.0.0.0:22", "127.0.0.1:5432"},
		{"5", "ss -tulnp", "rm -rf"},
	} {
		m := press(resize(modelWithFiles(), 80, 24), "^G", "Tab", test.key)
		m.ports = fixturePorts()
		for _, step := range []struct{ key, want string }{{"G", test.last}, {"j", test.last}, {"g", test.first}, {"k", test.first}} {
			m = press(m, step.key)
			// In ASCII mode, the divider and selection marker are both "|".
			r := m.rects().Bottom
			if m.activePanel == PanelFiles {
				r = m.rects().Files
			}
			pane := ansi.Strip(m.renderSplitPane(m.activePanel, r, true))
			_, selected, found := strings.Cut(pane, m.theme.Glyphs.SelectBar)
			line, _, _ := strings.Cut(selected, "\n")
			if !found || !strings.Contains(line, step.want) {
				t.Errorf("%s after %s, expected %q in selection %q", test.key, step.key, step.want, line)
			}
			if step.want == "rm -rf" && !strings.Contains(line, "!") {
				t.Error("selection hid the command warning")
			}
		}
	}
}

func TestDensityInRenderedPane(t *testing.T) {
	m := press(modelWithFiles(), "^G", "v")
	if strings.Contains(m.View().Content, "rwxr-x") {
		t.Error("35-column file list should prioritize names")
	}
	m = resize(m, 160, 45)
	if !strings.Contains(m.View().Content, "rwxr-x") {
		t.Error("wider right split should include permissions")
	}
	m = resize(m, 120, 36)
	m = press(m, "^G", "d", "^G", "d", "^G", "d")
	if !strings.Contains(m.View().Content, "1001") {
		t.Error("manual expanded density should override drawer default")
	}
	m = press(m, "^G", "d")
	if m.density != DensityAuto || strings.Contains(m.View().Content, "rwxr-x") {
		t.Error("expected return to automatic compact density")
	}
}

func TestRenderedFrames(t *testing.T) {
	for _, size := range [][2]int{{20, 1}, {40, 10}, {79, 24}, {80, 23}, {80, 24}, {100, 32}, {120, 36}, {160, 45}} {
		w, h := size[0], size[1]
		for _, mode := range []string{"0", "v", "h", "s"} {
			m := resize(NewModel(), w, h)
			m.host = strings.Repeat("a", 100)
			m = press(m, "^G", mode, "^G", "Tab", "5")
			frame := m.View().Content
			if lipgloss.Width(frame) != w || lipgloss.Height(frame) != h {
				t.Errorf("%dx%d mode %s got %dx%d", w, h, mode, lipgloss.Width(frame), lipgloss.Height(frame))
			}
			rows := strings.Split(ansi.Strip(frame), "\n")
			if w >= 80 && h >= 24 {
				if !strings.Contains(rows[h-2], "Esc") || !strings.Contains(strings.Join(rows[:h-1], "\n"), "Ctrl+G 5 Close") {
					t.Errorf("%dx%d mode %s lost active panel or shortcuts", w, h, mode)
				}
			} else if !strings.Contains(rows[h-1], "narrow") || m.focus != FocusTerm {
				t.Errorf("%dx%d missing narrow fallback", w, h)
			}
		}
	}
}

func TestPanelLabelsAndASCII(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	m := NewModel()
	m.host = "demo"
	m.ports = fixturePorts()
	m = press(resize(m, 80, 24), "^G", "Tab", "3", "G")
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"> PORTS", "Ctrl+G 3 Close", ":5432", "tcp"} {
		if !strings.Contains(view, want) {
			t.Errorf("compact view missing %q", want)
		}
	}
	for _, key := range []string{"1", "2", "3", "4", "5"} {
		m = press(m, key)
		for _, r := range ansi.Strip(m.View().Content) {
			if r > 127 {
				t.Fatalf("panel %s used %q in ASCII mode", key, r)
			}
		}
	}
	m = press(resize(m, 120, 36), "G")
	if !strings.Contains(ansi.Strip(m.View().Content), "[IRREVERSIBLE]") {
		t.Error("the warning should fit on the selected command")
	}
}

func TestStatusShortcuts(t *testing.T) {
	t.Setenv("LC_ALL", "en_US.UTF-8")
	for _, w := range []int{80, 100, 104, 120, 160} {
		m := resize(NewModel(), w, 24)
		m.host = strings.Repeat("x", 100)
		check := func(want ...string) {
			t.Helper()
			bar := ansi.Strip(m.renderStatusBar(m.rects()))
			lines := strings.Split(bar, "\n")
			if len(lines) != 3 || !strings.HasPrefix(lines[0], "┌") || !strings.HasSuffix(lines[2], "┘") {
				t.Fatalf("missing status frame: %q", bar)
			}
			if strings.Count(bar, "Ctrl+G q Quit") > 1 {
				t.Errorf("duplicate quit shortcut at %d columns: %s", w, bar)
			}
			for _, line := range lines {
				if lipgloss.Width(line) != w {
					t.Fatalf("expected %d cells in %q", w, line)
				}
			}
			for _, text := range want {
				if !strings.Contains(bar, text) {
					t.Errorf("missing %q at %d columns: %s", text, w, bar)
				}
			}
		}
		check("Ctrl+G Menu", "Ctrl+G 1-5 Panels", "Ctrl+G Tab Focus", "Ctrl+G z Hide", "Ctrl+G q Quit")
		m = press(m, "^G")
		check("Ctrl+G  Panels", "[1 Files]", "2 System", "3 Ports", "4 Disk", "5 Commands", "0 Reset", "Enter Close", "Esc Cancel")
		m = press(m, "1", "^G", "Left")
		check("Enter Open", "z Hide", "Esc Cancel")
		m = press(m, "Enter", "^G", "Tab")
		check("Esc Terminal", "Tab Next pane", "r Refresh", "x Close panel", "Ctrl+G q Quit")
		m.confirmQuit = true
		m = press(m, "^G", "q")
		check("Quit shmate and close its shell?", "Y Quit", "Enter/Esc Cancel")
	}
}

func TestPanelMenuNavigation(t *testing.T) {
	m := press(NewModel(), "^G", "Left")
	if m.menuPanel != PanelCmds || m.bottom == PanelCmds || !strings.Contains(ansi.Strip(m.View().Content), "[5 Commands]") {
		t.Fatal("moving left should highlight Commands without opening it")
	}
	m = press(m, "Enter")
	if m.bottom != PanelCmds || m.focus != FocusTerm || !m.filesOpen || !m.systemOpen {
		t.Fatal("Enter should replace the drawer without stealing input")
	}
	m = press(m, "^G", "Left", "Esc")
	if m.bottom != PanelCmds || m.focus != FocusTerm {
		t.Fatal("cancel should leave the original pane untouched")
	}
	m = press(m, "^G", "Tab", "^G", "Right", "Enter")
	if m.filesOpen || m.focus != FocusPanel || m.activePanel != PanelCmds {
		t.Fatal("closing Files from the menu should keep focus on Commands")
	}
	m = press(resize(m, 79, 24), "^G", "Enter")
	if m.focus != FocusTerm || m.bottom != PanelCmds {
		t.Fatal("a hidden panel menu should not accept a selection")
	}
}

func TestFilesWithoutColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, test := range []struct{ locale, marker string }{{"C", ">"}, {"en_US.UTF-8", "▸"}} {
		t.Setenv("LC_ALL", test.locale)
		m := modelWithFiles()
		m.directory.files = []fileRow{
			{name: "docs/", dir: true}, {name: "README.md", size: "2.4K"},
			{name: strings.Repeat("a", 60) + "/", dir: true},
		}
		m.directory.path = "/some/really/long/location/shmate"
		m.directory.truncated = true
		lines := m.renderPanelBody(PanelFiles, DensityCompact, 24, 10, false)
		for i, row := range lines {
			lines[i] = ansi.Strip(row)
			if lipgloss.Width(row) > 24 {
				t.Errorf("file row overflowed: %q", lines[i])
			}
		}
		if !strings.Contains(lines[0], "shmate 256+") || !strings.Contains(lines[2], test.marker+" docs/") || !strings.HasSuffix(lines[2], "DIR") || !strings.Contains(lines[4], "/") {
			t.Errorf("lost folder or path cues: %v", lines)
		}
		if !strings.Contains(lines[3], "README.md") || !strings.HasSuffix(lines[3], "2.4K") || strings.Contains(lines[3], test.marker) {
			t.Errorf("file should have only its size: %q", lines[3])
		}
	}
}

func TestSystemColorProfile(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	for _, test := range []struct {
		profile colorprofile.Profile
		want    string
	}{
		{colorprofile.ANSI, "ANSI 16"},
		{colorprofile.ANSI256, "ANSI 256"},
		{colorprofile.TrueColor, "TrueColor"},
		{colorprofile.ASCII, "Monochrome"},
		{colorprofile.NoTTY, "Monochrome"},
	} {
		next, _ := m.Update(tea.ColorProfileMsg{Profile: test.profile})
		m = next.(Model)
		frame := ansi.Strip(m.View().Content)
		if !strings.Contains(frame, "COLORS") || !strings.Contains(frame, test.want) {
			t.Errorf("missing profile %s in compact system panel", test.want)
		}
	}
}
