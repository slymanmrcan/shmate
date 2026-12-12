package app

import (
	"net/netip"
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
		case "^G":
			msg = tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl}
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

func TestPrefixFocus(t *testing.T) {
	for _, origin := range []FocusMode{FocusPanel, FocusTerm} {
		m := press(NewModel(), "^G", "1", "^G", "Tab", "3")
		if origin == FocusTerm {
			m = press(m, "Esc")
		}
		for _, keys := range [][]string{{"^G", "Esc"}, {"^G", "?"}, {"^G", "+", "Esc"}, {"^G", "d"}, {"^G", "q", "n"}} {
			if got := press(m, keys...).focus; got != origin {
				t.Errorf("%v changed focus from %d to %d", keys, origin, got)
			}
		}
		switched := press(m, "^G", "Tab")
		if switched.focus == origin || press(switched, "^G", "Tab").focus != origin {
			t.Errorf("focus did not toggle from %d and back", origin)
		}
		m = press(m, "^G", "x")
		if m.focus != origin || len(m.primary.Tabs) != 1 {
			t.Errorf("closing one tab left focus %d and tabs %v", m.focus, m.primary.Tabs)
		}
		m = press(m, "^G", "x")
		if m.focus != FocusTerm || m.layout != LayoutPure {
			t.Error("closing the last tab must restore the terminal")
		}
	}
}

func TestQuitRequiresExplicitYes(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{
		{Code: tea.KeyEnter}, {Code: tea.KeyEsc}, {Code: 'n', Text: "n"},
		{Code: 'y', Text: "y"}, {Code: 'Y', Text: "Y"},
	} {
		m := press(NewModel(), "^G", "1", "^G", "Tab", "^G", "q")
		next, cmd := m.Update(key)
		if key.String() == "y" || key.String() == "Y" {
			if cmd == nil {
				t.Fatal("confirmation did not quit")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Error("expected tea.QuitMsg")
			}
		} else if cmd != nil || next.(Model).focus != FocusPanel {
			t.Errorf("%v should cancel and restore panel focus", key)
		}
	}
}

func TestResizeRoutesKeysOnlyToVisiblePanes(t *testing.T) {
	m := press(modelWithFiles(), "^G", "s", "^G", "Tab")
	if m.activePane != PaneSecondary {
		t.Fatal("expected focus on the new secondary pane")
	}
	m = press(resize(m, 100, 32), "Tab", "j")
	if m.activePane != PanePrimary || m.selectedRow[PanelFiles] != 1 || m.selectedRow[PanelPorts] != 0 {
		t.Fatalf("input went to a hidden pane, rows %v", m.selectedRow)
	}
	m = resize(press(m, "^G"), 79, 24)
	m = press(m, "Tab", "j", "^G", "x", "^G", "2")
	if m.focus != FocusTerm || m.selectedRow[PanelFiles] != 1 || len(m.primary.Tabs) != 1 || m.primary.Tabs[0] != PanelFiles {
		t.Fatal("narrow terminal must keep focus and leave hidden tabs untouched")
	}
	m = resize(m, 160, 45)
	if m.focus != FocusTerm || !strings.Contains(m.View().Content, "SYS") {
		t.Error("enlarging the window should restore panes without stealing focus")
	}
	m = press(m, "^G", "Tab", "Tab", "^G", "x")
	if m.layout != LayoutRight || m.focus != FocusPanel || m.activePane != PanePrimary {
		t.Error("closing the secondary pane should focus the remaining pane")
	}
}

func TestZenAndDualPromotion(t *testing.T) {
	m := press(NewModel(), "^G", "s", "^G", "Tab", "Tab", "^G", "x")
	if k, ok := m.primary.Active(); !ok || k != PanelSys || m.focus != FocusPanel || !m.secondary.IsEmpty() {
		t.Fatal("secondary pane was not promoted after closing primary")
	}
	m = press(m, "^G", "z", "^G", "x", "^G", "Tab")
	if !m.zen || m.focus != FocusTerm || strings.Contains(m.View().Content, "SYS") {
		t.Fatal("Zen must hide and protect the active pane")
	}
	m = press(m, "^G", "z")
	if m.zen || m.focus != FocusTerm || !strings.Contains(m.View().Content, "SYS") {
		t.Error("Zen did not restore the saved pane")
	}
}

func TestNarrowSplitRequests(t *testing.T) {
	m := press(resize(NewModel(), 100, 32), "^G", "s")
	if m.layout != LayoutRight || !m.secondary.IsEmpty() {
		t.Fatal("a new split must not create an invisible secondary pane")
	}
	m = press(resize(m, 120, 36), "^G", "s", "^G", "z")
	m = press(resize(m, 100, 32), "^G", "2")
	if k, _ := m.primary.Active(); k != PanelSys || len(m.secondary.Tabs) != 1 {
		t.Fatal("opening a tab from Zen must target the visible pane")
	}
}

func TestListBoundsAndScrolling(t *testing.T) {
	for _, test := range []struct{ key, first, last string }{
		{"1", "conf.d/", "proxy_params"},
		{"3", "0.0.0.0:22", "127.0.0.1:5432"},
		{"5", "ss -tulnp", "rm -rf"},
	} {
		m := press(resize(modelWithFiles(), 80, 24), "^G", "h", "^G", "Tab", test.key)
		m.ports = fixturePorts()
		for _, step := range []struct{ key, want string }{{"G", test.last}, {"j", test.last}, {"g", test.first}, {"k", test.first}} {
			m = press(m, step.key)
			view := ansi.Strip(m.View().Content)
			_, selected, found := strings.Cut(view, m.theme.Glyphs.SelectBar)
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
	m = press(m, "^G", "h")
	if strings.Contains(m.View().Content, "rwxr-x") {
		t.Error("automatic bottom drawer should be compact")
	}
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
		for _, mode := range []string{"v", "h", "s"} {
			m := resize(NewModel(), w, h)
			m.host = strings.Repeat("a", 100)
			m = press(m, "^G", mode, "^G", "Tab", "1", "2", "3", "4", "5")
			frame := m.View().Content
			if lipgloss.Width(frame) != w || lipgloss.Height(frame) != h {
				t.Errorf("%dx%d mode %s got %dx%d", w, h, mode, lipgloss.Width(frame), lipgloss.Height(frame))
			}
			rows := strings.Split(ansi.Strip(frame), "\n")
			if w >= 80 && h >= 24 {
				if !strings.Contains(rows[h-2], "Esc") || !strings.Contains(strings.Join(rows[:h-1], "\n"), "5:CMDS") {
					t.Errorf("%dx%d mode %s lost active tab or shortcuts", w, h, mode)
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
	m = press(resize(m, 80, 24), "^G", "+", "3", "^G", "Tab", "G")
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"> 3:PORTS", ":5432", "tcp"} {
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
		check("Press Ctrl+G for the menu, then", "1 Files", "q Quit")
		m = press(m, "^G")
		check("Ctrl+G  Panels", "[1 Files]", "2 System", "3 Ports", "4 Disk", "5 Commands", "v Right", "h Bottom", "Enter Open", "Esc Cancel")
		m = press(m, "1")
		check("Press Ctrl+G for the menu, then", "Tab Focus panel", "z Hide")
		m = press(m, "^G")
		check("Ctrl+G  Panels", "z Hide", "Esc Cancel")
		m = press(m, "Tab")
		check("Esc Terminal", "r Refresh", "x Close")
		m = press(m, "+")
		check("Add tab", "5 Commands", "Esc Cancel")
		m = press(m, "Esc", "^G", "q")
		check("Quit shmate?", "y Quit", "Enter/Esc Cancel")
	}
}

func TestPanelMenuNavigation(t *testing.T) {
	m := press(NewModel(), "^G", "Left")
	if m.menuPanel != PanelCmds || m.layout != LayoutPure || !strings.Contains(ansi.Strip(m.View().Content), "[5 Commands]") {
		t.Fatal("moving left should highlight Commands without opening it")
	}
	m = press(m, "Right", "Right", "Enter")
	if active, _ := m.primary.Active(); active != PanelSys || len(m.primary.Tabs) != 1 || m.focus != FocusTerm {
		t.Fatal("Enter should only open the highlighted panel and restore terminal input")
	}
	m = press(m, "^G", "Left", "Esc")
	if active, _ := m.primary.Active(); active != PanelSys || len(m.primary.Tabs) != 1 || m.focus != FocusTerm {
		t.Fatal("cancel should leave the original pane untouched")
	}
	m = press(m, "^G", "Tab", "+", "Left", "Enter")
	if active, _ := m.primary.Active(); active != PanelFiles || m.focus != FocusPanel {
		t.Fatal("the tab picker should start on the active panel and restore panel focus")
	}
	m = press(resize(m, 79, 24), "^G", "Enter")
	if m.focus != FocusTerm || len(m.primary.Tabs) != 2 {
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
	m := press(resize(NewModel(), 80, 24), "^G", "2")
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
