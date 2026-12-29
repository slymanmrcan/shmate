package app

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestPanelViewLayoutAndSafety(t *testing.T) {
	t.Setenv("SHELL", filepath.Join(t.TempDir(), "no-shell"))
	for _, test := range []struct {
		side    string
		size    Rect
		visible panelSet
		labels  []string
	}{
		{"right", Rect{40, 30}, panelSet{PanelFiles: true, PanelSys: true}, []string{"FILES", "nginx.conf", "SYS", "CPU", "RAM", "DISK"}},
		{"bottom", Rect{90, 9}, panelSet{PanelPorts: true}, []string{"PORTS", "Disk", "Commands", "127.0.0.1:5432"}},
	} {
		m := modelWithFiles()
		m.ports = fixturePorts()
		m.SetPanelView(test.side, 0)
		m = resize(m, test.size.W, test.size.H)
		if err := m.StartShell(); err != nil || m.shell != nil || !m.readOnly() {
			t.Fatalf("%s started a shell: %v", test.side, err)
		}
		frame := ansi.Strip(m.View().Content)
		for _, label := range test.labels {
			if !strings.Contains(frame, label) {
				t.Fatalf("missing %q in %s:\n%s", label, test.side, frame)
			}
		}
		if m.rects().Term != (Rect{}) || m.rects().Status != (Rect{}) ||
			strings.Contains(frame, "Quit") || strings.Contains(frame, "["+m.theme.Glyphs.Err+"]") {
			t.Fatalf("unexpected shell or controls in %s:\n%s", test.side, frame)
		}
		next, _ := m.Update(tea.PasteMsg{Content: "echo ignored\n"})
		m = press(next.(Model), "Enter", "^G", "z", "x", "Esc", "^C")
		m = ctrlDigit(m, '9')
		if m.focus != FocusPanel || m.preview != nil || m.visiblePanels() != test.visible || m.zen {
			t.Fatalf("unexpected layout or preview in %s", test.side)
		}
		next, _ = m.Update(m.Init()())
		if next.(Model).pendingTicks != test.visible {
			t.Fatalf("%s refreshed hidden panels", test.side)
		}
		for _, size := range []Rect{test.size, {1, 1}, {12, 2}, {24, 5}, {52, 12}} {
			m = resize(m, size.W, size.H)
			frame := m.View().Content
			if lipgloss.Width(frame) != size.W || lipgloss.Height(frame) != size.H {
				t.Fatalf("%s overflowed %+v: %q", test.side, size, frame)
			}
		}
		m = press(m, "q")
		if m.focus != FocusQuitConfirm || !strings.Contains(m.View().Content, "Close split") || press(m, "Esc").focus != FocusPanel {
			t.Fatal("quit should confirm closing just the split")
		}
	}
}

func TestPanelViewNavigation(t *testing.T) {
	m := modelWithFiles()
	m.SetPanelView("right", 0)
	m = resize(m, 40, 30)
	m = clickAt(m, 2, 4)
	if m.selectedRow[PanelFiles] != 1 || press(m, "Tab").activePanel != PanelSys || ctrlDigit(m, '3').bottom != 0 {
		t.Fatal("right split selection or focus escaped the column")
	}
	for _, width := range []int{90, 28} {
		m := NewModel()
		m.SetPanelView("bottom", 0)
		m.ports = fixturePorts()
		m = resize(m, width, 9)
		next, _ := m.Update(tea.MouseWheelMsg{X: 3, Y: 3, Button: tea.MouseWheelDown})
		if next.(Model).selectedRow[PanelPorts] != 1 {
			t.Fatal("wheel did not move in a standalone drawer")
		}
		text := strings.ToUpper(ansi.Strip(m.View().Content))
		left, _, ok := strings.Cut(text, "DISK")
		m = clickAt(m, lipgloss.Width(left), 0)
		if !ok || m.bottom != PanelDisk || !m.dirLoading || press(m, "Tab").bottom != PanelCmds {
			t.Fatalf("cannot switch drawer tabs at %d: %s", width, text)
		}
		m = press(m, "Right", "Right", "Shift+Tab", "1")
		if m.bottom != PanelCmds || m.activePanel != PanelCmds || ctrlDigit(m, '3').bottom != PanelPorts {
			t.Fatal("drawer focus escaped the bottom split")
		}
		if !strings.Contains(resize(m, 16, 6).View().Content, "CMDS") {
			t.Fatal("the selected tab must stay visible when the tab bar does not fit")
		}
	}
}

func TestPanelViewFollowsSeparateShell(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("/bin/sh", "-c", `while IFS= read -r path; do cd "$path" || exit 1; pwd; done`)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		in.Close()
		cmd.Wait()
	}()
	reader := bufio.NewScanner(out)
	m := NewModel()
	m.SetPanelView("right", cmd.Process.Pid)
	for _, name := range []string{"one", "two"} {
		path := filepath.Join(dir, name)
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Fprintln(in, path); err != nil || !reader.Scan() {
			t.Fatalf("cannot change shell directory: %v", err)
		}
		next, _ := m.Update(m.refreshDirectory()())
		m = next.(Model)
		if filepath.Base(m.directory.path) != name {
			t.Fatalf("expected %q, split showed %q", name, m.directory.path)
		}
	}
}
