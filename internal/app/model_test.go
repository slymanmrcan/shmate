package app

import (
	"image/color"
	"net/netip"
	"regexp"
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
		case "^A", "^C", "^G", "^O", "^Q":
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

func ctrlDigit(m Model, digit rune) Model {
	next, _ := m.Update(tea.KeyPressMsg{Code: digit, Mod: tea.ModCtrl})
	return next.(Model)
}

func TestDirectPanelShortcuts(t *testing.T) {
	m := NewModel()
	for _, digit := range "125439901" {
		key := string(digit)
		if digit == '9' {
			key = "z"
		}
		want := press(m, "^G", key)
		m = ctrlDigit(m, digit)
		if m.panelLayout != want.panelLayout || m.activePanel != want.activePanel || m.zen != want.zen || m.focus != FocusTerm {
			t.Fatalf("Ctrl+%c did not match the menu action", digit)
		}
	}
	if !m.ctrlDigits || !strings.Contains(ansi.Strip(m.View().Content), "9 Hide") {
		t.Fatal("a distinct Ctrl+digit should enable direct hints without a capability report")
	}
	m = ctrlDigit(press(m, "^G", "Tab"), '5')
	if m.focus != FocusPanel || m.activePanel != PanelCmds {
		t.Fatal("changing the drawer should keep panel focus")
	}
	m = ctrlDigit(press(m, "^G"), '5')
	if m.focus != FocusPanel || m.bottom != 0 {
		t.Fatal("direct shortcut from the menu should restore focus and close Commands")
	}
	m = resize(m, 79, 24)
	if ctrlDigit(m, '0').panelLayout != m.panelLayout {
		t.Fatal("narrow view changed hidden panels")
	}
	for _, key := range []tea.KeyPressMsg{
		{Code: '1', Text: "1"}, {Code: tea.KeyEsc}, {Code: '@', Mod: tea.ModCtrl},
		{Code: '1', Mod: tea.ModAlt | tea.ModCtrl}, {Code: '1', Mod: tea.ModCtrl, IsRepeat: true},
	} {
		m := NewModel()
		next, _ := m.Update(key)
		if next.(Model).panelLayout != m.panelLayout {
			t.Errorf("unexpected panel action from %+v", key)
		}
	}
}

func clickAt(m Model, x, y int) Model {
	next, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return next.(Model)
}

func TestNativeSelectionAndPanelClicks(t *testing.T) {
	m := resize(modelWithFiles(), 80, 24)
	closeButton := "[" + m.theme.Glyphs.Err + "]"
	for _, state := range []Model{m, press(m, "^G", "z"), press(m, "^G", "Esc"), press(m, "^Q", "Esc")} {
		v := state.View()
		if v.MouseMode != tea.MouseModeNone || !strings.Contains(ansi.Strip(v.Content), "Drag to select") ||
			strings.Contains(v.Content, closeButton) || !clickAt(state, 77, 0).filesOpen {
			t.Fatal("terminal focus should leave a drag to the terminal and hide mouse buttons")
		}
	}
	menu := press(m, "^G")
	if v := menu.View(); v.MouseMode != tea.MouseModeCellMotion || !strings.Contains(v.Content, closeButton) {
		t.Fatal("opening the menu should enable panel clicks and show close buttons")
	}
	if closed := clickAt(menu, 77, 0); closed.filesOpen || closed.View().MouseMode != tea.MouseModeNone {
		t.Fatal("a menu click should return mouse control to the shell")
	}
	for _, label := range []string{"Hide", "Restore", "Reset"} {
		m = press(m, "^G")
		row := strings.Split(ansi.Strip(m.View().Content), "\n")[m.height-2]
		left, _, ok := strings.Cut(row, label)
		m = clickAt(m, lipgloss.Width(left), m.height-2)
		if !ok || m.focus != FocusTerm || m.zen != (label == "Hide") {
			t.Fatalf("unreachable %s control in %q", label, row)
		}
	}
	panel := clickAt(menu, m.rects().Term.W+4, 4)
	if panel.focus != FocusPanel || panel.selectedRow[PanelFiles] != 1 || panel.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("clicking a file from the menu should focus the list")
	}
	if clickAt(panel, 0, 0).View().MouseMode != tea.MouseModeNone || press(panel, "Esc").View().MouseMode != tea.MouseModeNone {
		t.Fatal("returning to the shell should restore text selection")
	}
}

func TestMouseControls(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeSystemFixture(t, home, ".config/shmate/config.json", `{"mouse":true}`)
	for _, size := range [][2]int{{80, 24}, {101, 31}, {160, 45}} {
		w, h := size[0], size[1]
		m := resize(NewModel(), w, h)
		if err := m.LoadConfig(); err != nil {
			t.Fatal(err)
		}
		if m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal("expected mouse reporting")
		}
		// Locate targets in the displayed cells, independently of the hit boxes.
		click := func(y int, label string) {
			t.Helper()
			line := strings.Split(ansi.Strip(m.View().Content), "\n")[y]
			before, _, ok := strings.Cut(line, label)
			if !ok {
				t.Fatalf("missing %q on row %d: %s", label, y, line)
			}
			m = clickAt(m, lipgloss.Width(before), y)
		}
		closeButton := "[" + m.theme.Glyphs.Err + "]"
		click(0, closeButton)
		if m.filesOpen || !m.systemOpen {
			t.Fatal("closing Files also affected System")
		}
		click(0, closeButton)
		click(m.rects().Term.H+1, closeButton)
		if m.activePanel != 0 || m.visiblePanels() != (panelSet{}) || m.focus != FocusTerm {
			t.Fatal("close targets did not follow the expanded panes")
		}
		click(h-2, "Files")
		click(h-2, "System")
		click(h-2, "Commands")
		if !m.filesOpen || !m.systemOpen || m.bottom != PanelCmds || m.focus != FocusTerm {
			t.Fatal("footer clicks should open panels and preserve shell input")
		}
		click(m.rects().Files.H+1, closeButton)
		click(h-2, "Hide")
		if !m.zen {
			t.Fatal("Hide did not hide the panels")
		}
		click(h-2, "Restore")
		if m.zen || m.systemOpen || m.bottom != PanelCmds {
			t.Fatal("Restore lost the panel selection")
		}
		click(h-2, "Menu")
		if m.focus != FocusPrefix {
			t.Fatal("Menu click did not open the menu")
		}
		click(h-2, "Ports")
		if m.focus != FocusTerm || m.bottom != PanelPorts {
			t.Fatal("clicking a menu item should dismiss the menu and switch the drawer")
		}
		click(h-2, "Reset")
		if m.panelLayout != m.startup {
			t.Fatal("Reset did not restore the startup layout")
		}
		click(0, "FILES")
		if m.focus != FocusPanel || m.activePanel != PanelFiles {
			t.Fatal("clicking the panel title should focus it")
		}
		m = clickAt(m, 0, 0)
		if m.focus != FocusTerm {
			t.Fatal("clicking the terminal should return focus")
		}
	}
}

func TestIgnoreUnrelatedMouseEvents(t *testing.T) {
	m := NewModel()
	m.mouse = new(true)
	for _, msg := range []tea.Msg{
		tea.MouseClickMsg{X: 117, Button: tea.MouseRight},
		tea.MouseClickMsg{X: 117, Button: tea.MouseLeft, Mod: tea.ModShift},
		tea.MouseClickMsg{X: 117, Y: 1, Button: tea.MouseLeft},
		tea.MouseReleaseMsg{X: 117, Button: tea.MouseLeft},
		tea.MouseClickMsg{X: 0, Y: 34, Button: tea.MouseLeft},
	} {
		next, cmd := m.Update(msg)
		if next.(Model).panelLayout != m.panelLayout || next.(Model).focus != FocusTerm || cmd != nil {
			t.Errorf("unrelated event changed controls: %v", msg)
		}
	}
	m.confirmQuit = true
	m = clickAt(press(m, "^G", "q"), 117, 0)
	if m.focus != FocusQuitConfirm || !m.filesOpen {
		t.Fatal("mouse click bypassed quit confirmation")
	}
	m = resize(press(m, "Esc"), 79, 24)
	if m.View().MouseMode != tea.MouseModeNone || !clickAt(m, 76, 0).filesOpen {
		t.Fatal("narrow terminal should release the mouse")
	}
}

func TestDrawerTabsAndPortHeading(t *testing.T) {
	for _, size := range []Rect{{80, 24}, {120, 36}} {
		m := resize(modelWithFiles(), size.W, size.H)
		m.mouse = new(true)
		m.ports = fixturePorts()
		r := m.rects()
		click := func(label string) {
			t.Helper()
			header := strings.Split(ansi.Strip(m.View().Content), "\n")[r.Term.H+1]
			before, _, ok := strings.Cut(header, label)
			if !ok {
				t.Fatalf("missing %q in %q", label, header)
			}
			m = clickAt(m, lipgloss.Width(before), r.Term.H+1)
		}
		for _, kind := range []PanelKind{PanelDisk, PanelCmds, PanelPorts} {
			click(panelNames[kind].menu)
			if m.bottom != kind || m.focus != FocusTerm || m.rects() != r {
				t.Fatalf("switching to %s changed focus or pane sizes", kind.Label())
			}
		}
		m = clickAt(m, 5, r.Term.H+2)
		if m.focus != FocusTerm {
			t.Fatal("column headings selected a socket")
		}
		m = clickAt(m, 5, r.Term.H+4)
		if m.focus != FocusPanel || m.activePanel != PanelPorts || m.selectedRow[PanelPorts] != 1 {
			t.Fatal("the second displayed port should be selected")
		}
		m = press(m, "^G")
		click("Disk")
		if m.focus != FocusPanel || m.activePanel != PanelDisk || m.bottom != PanelDisk {
			t.Fatal("the menu should use the focused tab's visible width")
		}
		m.mouse = new(false)
		click("Ports")
		if m.bottom != PanelDisk {
			t.Fatal("a disabled mouse switched tabs")
		}
	}
}

func TestDividerUsesVisibleSnapshots(t *testing.T) {
	m := modelWithFiles()
	m.Mode = ModeSafe
	m.directory.total, m.directory.used, m.directory.available = 100, 75, 25
	m.system = systemInfo{cpu: 24, ram: 100}
	divider := func() string {
		t.Helper()
		r := m.rects()
		row := ansi.Strip(m.drawerDivider(r, false))
		if lipgloss.Width(row) != r.Term.W {
			t.Fatalf("expected %d cells in %q", r.Term.W, row)
		}
		return row
	}
	for _, w := range []int{80, 97, 98, 120, 160} {
		m = resize(m, w, 36)
		row := divider()
		for _, want := range []string{"CPU", "24%", "RAM", "100%", "DISK", "75%"} {
			if !strings.Contains(row, want) {
				t.Fatalf("missing %q in %q", want, row)
			}
		}
	}
	m = press(m, "^G", "2")
	if row := divider(); strings.Contains(row, "CPU") || !strings.Contains(row, "DISK") {
		t.Fatalf("hidden System still on divider: %q", row)
	}
	m = press(m, "^G", "1")
	if divider() != strings.Repeat(m.theme.Glyphs.HRule, m.rects().Term.W) {
		t.Fatal("drawer alone should not show hidden sources")
	}
	m = press(m, "^G", "4")
	if !strings.Contains(divider(), "75%") {
		t.Fatal("Disk can supply storage without Files")
	}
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
	want := panelSet{PanelFiles: true, PanelSys: true, PanelPorts: true}
	if m.focus != FocusTerm || m.visiblePanels() != want || m.bottom != PanelPorts {
		t.Fatalf("startup panels %v, focus %d", m.visiblePanels(), m.focus)
	}
	closed := press(m, "^G", "1")
	if closed.filesOpen || closed.rects().System.H != 33 || closed.bottom != PanelPorts || closed.focus != FocusTerm {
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
	term.confirmQuit = false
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

func TestQuickQuit(t *testing.T) {
	term := NewModel()
	panel := press(term, "^G", "Tab")
	panel.preview = &textPreview{name: "example", text: "preview"}
	safe := NewModel()
	safe.Mode = ModeSafe
	for _, origin := range []Model{term, panel, safe, press(term, "^G", "z"), resize(term, 20, 10)} {
		m := press(origin, "^Q")
		if m.focus != FocusQuitConfirm || m.returnFocus != origin.focus || m.rects() != origin.rects() {
			t.Fatal("Ctrl+Q should ask before closing, without resizing")
		}
		if got := press(m, "^Q", "Esc"); got.focus != origin.focus || got.preview != origin.preview {
			t.Fatal("cancel should restore the original view")
		}
		if _, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"}); cmd == nil || cmd() != tea.Quit() {
			t.Fatal("y should confirm quick quit")
		}
	}
	key := tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl}
	term.confirmQuit = false
	if _, cmd := term.Update(key); cmd == nil || cmd() != tea.Quit() {
		t.Fatal("Ctrl+Q should respect confirm_quit")
	}
	key.IsRepeat = true
	if _, cmd := term.Update(key); cmd != nil {
		t.Fatal("repeated key should not trigger quit")
	}
	term.shortcuts["menu"] = "ctrl+q"
	if press(term, "^Q").focus != FocusPrefix {
		t.Fatal("a configured menu key must take priority")
	}
}

func TestQuitButtons(t *testing.T) {
	// Find the buttons in the rendered terminal, independently of the hit boxes.
	button := func(m Model, row int, label string) tea.MouseClickMsg {
		t.Helper()
		line := strings.Split(ansi.Strip(m.View().Content), "\n")[row]
		before, _, ok := strings.Cut(line, label)
		if !ok {
			t.Fatalf("missing %q on row %d: %s", label, row, line)
		}
		return tea.MouseClickMsg{X: lipgloss.Width(before), Y: row, Button: tea.MouseLeft}
	}
	t.Setenv("LC_ALL", "C")
	for _, size := range []Rect{{80, 24}, {121, 36}} {
		term := resize(NewModel(), size.W, size.H)
		prod := term
		prod.Mode = ModeProduction
		always := term
		always.mouse = new(true)
		for _, origin := range []Model{always, press(term, "^G", "Tab"), press(term, "^G"), prod, press(prod, "^G")} {
			click := button(origin, size.H-3, "Quit]")
			next, cmd := origin.Update(click)
			m := next.(Model)
			if cmd != nil || m.focus != FocusQuitConfirm {
				t.Fatal("clicking Quit should open the prompt")
			}
			if next, cmd := m.Update(click); cmd != nil || next.(Model).focus != FocusQuitConfirm {
				t.Fatal("a double click must not confirm quit")
			}
			next, cmd = m.Update(button(m, size.H-2, "Cancel]"))
			if cmd != nil || next.(Model).focus != m.returnFocus || next.(Model).focus == FocusPrefix {
				t.Fatal("Cancel should restore input focus")
			}
			if _, cmd := m.Update(button(m, size.H-2, "Quit]")); cmd == nil || cmd() != tea.Quit() {
				t.Fatal("clicking Y Quit should exit")
			}
			origin.confirmQuit = false
			if _, cmd := origin.Update(click); cmd == nil || cmd() != tea.Quit() {
				t.Fatal("quit button ignored confirm_quit")
			}
			origin.mouse = new(false)
			if _, cmd := origin.Update(click); cmd != nil {
				t.Fatal("quit button active with mouse disabled")
			}
		}
	}
}

func TestDefaultQuitConfirmation(t *testing.T) {
	for _, origin := range []Model{NewModel(), press(NewModel(), "^G", "Tab", "Tab"), press(NewModel(), "^G", "z"), resize(NewModel(), 40, 15)} {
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
	if m.focus != FocusTerm || !strings.Contains(ansi.Strip(m.View().Content), "Ctrl+Q Quit") {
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
				header := rows[m.rects().Term.H+1]
				if !strings.Contains(rows[h-2], "Esc") || !strings.Contains(header, "CMDS") || !strings.Contains(header, "["+m.theme.Glyphs.Err+"]") {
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
	for _, want := range []string{"> PORTS", "RO  [x]", ":5432", "tcp"} {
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

func TestProductionLabelPersists(t *testing.T) {
	for _, profile := range []colorprofile.Profile{colorprofile.ASCII, colorprofile.ANSI, colorprofile.TrueColor} {
		m := NewModel()
		m.Mode = ModeProduction
		m.host = strings.Repeat("x", 100)
		next, _ := m.Update(tea.ColorProfileMsg{Profile: profile})
		m = next.(Model)
		for _, size := range []Rect{{120, 36}, {80, 24}, {79, 24}, {40, 12}, {22, 6}, {10, 1}} {
			base := resize(m, size.W, size.H)
			for _, state := range []Model{base, press(base, "Tab"), press(base, "^G"),
				press(base, "^G", "z"), press(base, "q")} {
				v := state.View()
				bar := ansi.Strip(state.renderStatusBar(state.rects()))
				if !strings.Contains(bar, "PROD") || strings.Contains(bar, "History") ||
					strings.Contains(bar, "Terminal") || strings.Contains(bar, "close its shell") {
					t.Fatalf("misleading production bar %q", bar)
				}
				if lipgloss.Width(v.Content) != size.W || lipgloss.Height(v.Content) != size.H {
					t.Fatalf("wrong production dimensions at %v: %q", size, ansi.Strip(v.Content))
				}
			}
		}
		m.Mode = ModeSafe
		content := ansi.Strip(m.View().Content)
		if strings.Contains(content, "PROD") || !strings.Contains(content, "SAFE MODE") {
			t.Fatalf("unexpected safe overview %q", content)
		}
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
			if strings.Count(bar, " Quit]") > 1 {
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
		check("Ctrl+G Menu", "Ctrl+G then key", "1 Files", "2 System", "3 Ports", "4 Disk", "5 Commands", "z Hide", "0 Reset", "Ctrl+Q Quit", "Ctrl+G then Tab to focus a panel")
		next, _ := m.Update(tea.KeyboardEnhancementsMsg{Flags: 1})
		m = next.(Model)
		check("Ctrl + number", "1 Files", "9 Hide", "0 Reset", "Ctrl+G Menu", "Ctrl+Q Quit")
		m = press(m, "^G", "z")
		check("9 Restore", "0 Reset")
		m = press(m, "^G", "z")
		m = press(m, "^G")
		check("Ctrl+G  Panels", "[1 Files]", "2 System", "3 Ports", "4 Disk", "5 Commands", "0 Reset", "Enter Close", "Esc Cancel")
		m = press(m, "1", "^G", "Left")
		check("Enter Open", "z Hide", "Esc Cancel")
		m = press(m, "Enter", "^G", "Tab")
		check("Esc Terminal", "Tab Next pane", "r Refresh", "x Close panel", "[q Quit]")
		m.confirmQuit = true
		m = press(m, "^G", "q")
		check("Quit shmate and close its shell?", "Running jobs may stop", "Y Quit", "Enter/Esc Cancel")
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
	colorCode := regexp.MustCompile(`\x1b\[(?:[0-9]+;)*(?:[349][0-7]|10[0-7]|[34]8;[25];[0-9;]+)m`)
	for _, test := range []struct {
		profile colorprofile.Profile
		code    string
	}{
		{colorprofile.ANSI, "\x1b[35mHOST"},
		{colorprofile.ANSI256, "\x1b[38;5;"},
		{colorprofile.TrueColor, "\x1b[38;2;"},
		{colorprofile.ASCII, ""},
		{colorprofile.NoTTY, ""},
	} {
		next, _ := m.Update(tea.ColorProfileMsg{Profile: test.profile})
		m = next.(Model)
		content := m.View().Content
		if test.code == "" {
			if colorCode.MatchString(content) {
				t.Errorf("%s emitted a color sequence", test.profile)
			}
		} else if !strings.Contains(content, test.code) {
			t.Errorf("%s missing color sequence %q", test.profile, test.code)
		}
		frame := ansi.Strip(content)
		if strings.Contains(frame, "COLORS") || !strings.Contains(frame, "HOST") {
			t.Errorf("unexpected compact system panel for %s", test.profile)
		}
	}
}

func TestPanelPalette(t *testing.T) {
	m := resize(modelWithFiles(), 80, 24)
	next, cmd := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	if cmd == nil {
		t.Fatal("expected a terminal background query")
	}
	m = next.(Model)
	dark := m.View().Content
	next, _ = m.Update(tea.BackgroundColorMsg{Color: color.White})
	m = next.(Model)
	light := m.View().Content
	if dark == light || ansi.Strip(dark) != ansi.Strip(light) {
		t.Fatal("background changes should only change the palette")
	}
	for _, kind := range []PanelKind{PanelFiles, PanelSys, m.bottom} {
		style := m.panelTitle(kind)
		if !strings.Contains(light, style.Render(kind.Label())) ||
			!strings.Contains(light, style.Underline(true).Render(panelNames[kind].menu)) {
			t.Errorf("%s heading and footer should share a color", kind.Label())
		}
	}
}

func TestDiskUsageColors(t *testing.T) {
	next, _ := NewModel().Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	m := next.(Model)
	for _, test := range []struct {
		pct   int
		style lipgloss.Style
	}{
		{74, m.theme.OK}, {75, m.theme.Warn}, {89, m.theme.Warn}, {90, m.theme.Err}, {100, m.theme.Err},
	} {
		line := m.diskUsage(test.pct, 24)
		if !strings.Contains(line, test.style.Render(strings.Repeat(m.theme.Glyphs.BarFill, test.pct*8/100))) ||
			lipgloss.Width(line) != 24 {
			t.Errorf("unexpected usage bar at %d%%: %q", test.pct, line)
		}
	}
}

func TestSSHPanelIndicators(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "192.0.2.1 5123 192.0.2.2 22")
	t.Setenv("SSH_TTY", "/dev/pts/1")
	for _, size := range []Rect{{80, 24}, {120, 36}, {160, 45}} {
		m := resize(modelWithFiles(), size.W, size.H)
		m.ports = fixturePorts()
		m.pendingTicks = panelSet{PanelSys: true, PanelPorts: true}
		m.Mode = ModeProduction
		m.host = strings.Repeat("h", 100)
		frame := ansi.Strip(m.View().Content)
		for _, want := range []string{"SSH hhh", "PROD", "FILES  7", "PORTS  2", "2s  RO", "3s  RO", "LOCAL", "ANY"} {
			if !strings.Contains(frame, want) {
				t.Fatalf("missing %q at %v\n%s", want, size, frame)
			}
		}
		if strings.Contains(frame, "192.0.2.") || lipgloss.Width(frame) != size.W || lipgloss.Height(frame) != size.H {
			t.Fatal("unexpected SSH information or size")
		}
		m = press(m, "Tab", "G")
		if !strings.Contains(ansi.Strip(m.View().Content), "FILES  7/7") {
			t.Fatal("missing position in focused list")
		}
	}
	t.Setenv("SSH_TTY", "")
	if NewModel().ssh {
		t.Fatal("non-PTY environment should not show an SSH label")
	}
}

func TestMouseListSelectionAndWheel(t *testing.T) {
	m := resize(modelWithFiles(), 80, 24)
	m.ports = fixturePorts()
	m.ports.partial = true
	r := m.rects()
	x := r.Term.W + 4
	wheel := func(x, y int, button tea.MouseButton) {
		next, _ := m.Update(tea.MouseWheelMsg{X: x, Y: y, Button: button})
		m = next.(Model)
	}
	wheel(x, 3, tea.MouseWheelDown)
	if m.focus != FocusTerm || m.selectedRow[PanelFiles] != 0 {
		t.Fatal("scroll stole shell focus")
	}
	m = clickAt(press(m, "^G"), x, 4)
	if m.focus != FocusPanel || m.activePanel != PanelFiles || m.selectedRow[PanelFiles] != 1 || m.preview != nil {
		t.Fatal("click should select the second file without opening it")
	}
	wheel(1, 1, tea.MouseWheelDown)
	if m.selectedRow[PanelFiles] != 1 {
		t.Fatal("wheel outside list changed selection")
	}
	wheel(x, 4, tea.MouseWheelDown)
	if m.selectedRow[PanelFiles] != 2 {
		t.Fatal("file wheel did not move selection")
	}
	m = clickAt(m, 5, r.Term.H+2)
	if m.activePanel != PanelFiles {
		t.Fatal("partial warning is not a socket")
	}
	m = clickAt(m, 5, r.Term.H+4)
	if m.activePanel != PanelPorts || m.selectedRow[PanelPorts] != 1 {
		t.Fatal("wrong endpoint selected after partial warning")
	}
	wheel(5, r.Term.H+4, tea.MouseWheelUp)
	if m.selectedRow[PanelPorts] != 0 {
		t.Fatal("socket wheel did not move selection")
	}
	m = press(m, "5")
	m = clickAt(m, 4, r.Term.H+4)
	if m.activePanel != PanelCmds || m.selectedRow[PanelCmds] != 1 {
		t.Fatal("reference heading blocked selection")
	}
	m.mouse = new(false)
	wheel(4, r.Term.H+4, tea.MouseWheelDown)
	if m.selectedRow[PanelCmds] != 1 {
		t.Fatal("disabled mouse changed selection")
	}
}
