package app

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestMissingConfigKeepsDefaultsWithoutWriting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	m := NewModel()
	before := m.visiblePanels()
	if err := m.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if m.visiblePanels() != before || m.activePanel != PanelFiles || !m.confirmQuit || m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("missing config changed the startup layout")
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatalf("unexpected config directory: %v", err)
	}
}

func TestStartupConfigAndReset(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "shmate")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.json")
	example, err := os.ReadFile("../../config.example.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		config string
		want   panelLayout
		active PanelKind
	}{
		{string(example), panelLayout{true, true, PanelPorts}, PanelFiles},
		{`{"files":false}`, panelLayout{false, true, PanelPorts}, PanelSys},
		{`{"system":false,"bottom":"disk"}`, panelLayout{true, false, PanelDisk}, PanelFiles},
		{`{"bottom":"ports"}`, panelLayout{true, true, PanelPorts}, PanelFiles},
		{`{"files":false,"system":false,"bottom":"commands"}`, panelLayout{false, false, PanelCmds}, PanelCmds},
		{`{"files":false,"system":false,"bottom":"none"}`, panelLayout{}, 0},
	} {
		if err := os.WriteFile(path, []byte(test.config), 0600); err != nil {
			t.Fatal(err)
		}
		m := NewModel()
		if err := m.LoadConfig(); err != nil {
			t.Fatal(err)
		}
		if m.panelLayout != test.want || m.activePanel != test.active || m.focus != FocusTerm || !m.confirmQuit || m.View().MouseMode != tea.MouseModeNone {
			t.Errorf("%s: got layout %+v active %v", test.config, m.panelLayout, m.activePanel)
		}
		m = press(m, "^G", "s", "^G", "z", "^G", "0")
		if m.panelLayout != test.want || m.activePanel != test.active || m.zen {
			t.Errorf("%s: reset did not restore the configured panels", test.config)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != test.config {
			t.Errorf("config changed during session: %q, %v", got, err)
		}
	}
}

func TestInvalidStartupConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "shmate")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.json")
	for _, data := range []string{
		"", "null", "[]", "{} {}", `{"files":"false"}`, `{"system":null}`, `{"bottom":"files"}`, `{"system":false,"other":true}`,
		`{"confirm_quit": "false"}`, `{"shortcuts":null}`, `{"shortcuts":{"unknown":"a"}}`,
		`{"shortcuts":{"quit":"x"}}`, `{"shortcuts":{"quit":""}}`, `{"shortcuts":{"system":"j"}}`,
		`{"shortcuts":{"menu":"q"}}`, `{"shortcuts":{"menu":"ctrl+i"}}`, `{"shortcuts":{"quit":"F8"}}`,
		`{"confirm_quit":true,"shortcuts":{"menu":"ctrl+o","quit":2}}`,
		`{"mouse":null}`, `{"direct_shortcuts":[]}`, `{"direct_shortcuts":{"files":null}}`,
		`{"direct_shortcuts":{"quit":"ctrl+6"}}`, `{"direct_shortcuts":{"files":"ctrl+2"}}`,
		`{"direct_shortcuts":{"files":"1"}}`, `{"direct_shortcuts":{"files":"ctrl+c"}}`,
		`{"mouse":false,"direct_shortcuts":{"files":"ctrl+10"}}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		m := NewModel()
		before := m.startup
		if err := m.LoadConfig(); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%q should report a config error with its path, got %v", data, err)
		}
		if m.panelLayout != before || m.startup != before || !m.confirmQuit || m.mouse != nil ||
			!maps.Equal(m.shortcuts, defaultShortcuts()) || !maps.Equal(m.directShortcuts, defaultDirectShortcuts()) {
			t.Errorf("partially applied invalid config: %s", data)
		}
	}
}

func TestDirectShortcutConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "shmate")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	config := `{"mouse":false,"bottom":"none","shortcuts":{"files":"f","menu":"ctrl+o"},
		"direct_shortcuts":{"files":"Ctrl+2","system":"ctrl+1","ports":"","disk":"","hide":"ctrl+7","reset":"ctrl+6"}}`
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	m := NewModel()
	if err := m.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if m.View().MouseMode != tea.MouseModeNone || press(m, "^O").View().MouseMode != tea.MouseModeNone || !clickAt(m, 117, 0).filesOpen ||
		!strings.Contains(ansi.Strip(m.View().Content), "Ctrl+O f Close") {
		t.Fatal("mouse off should disable clicks and show the configured close key")
	}
	m = ctrlDigit(ctrlDigit(ctrlDigit(m, '1'), '3'), '4')
	if m.systemOpen || !m.filesOpen || m.bottom != 0 {
		t.Fatal("swapped and disabled direct keys did not apply")
	}
	bar := ansi.Strip(m.renderStatusBar(m.rects()))
	for _, label := range []string{"2 Files", "1 System", "7 Hide", "6 Reset", "Ctrl+O Menu"} {
		if !strings.Contains(bar, label) {
			t.Errorf("missing %q in %q", label, bar)
		}
	}
	m = ctrlDigit(m, '7')
	if !m.zen || ctrlDigit(m, '6').panelLayout != m.startup {
		t.Fatal("custom Hide or Reset failed")
	}
	m = press(ctrlDigit(m, '6'), "^O", "f")
	if m.filesOpen || !ctrlDigit(m, '2').filesOpen {
		t.Fatal("menu bindings should remain independent of direct bindings")
	}
}

func TestConfiguredShortcuts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "shmate")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.json")
	config := `{"bottom":"none","confirm_quit":false,"shortcuts":{
		"menu":"Ctrl+O", "quit":"e", "files":"f", "system":"p", "focus":"t",
		"hide":"a", "close":"c", "refresh":"u", "density":"b", "history":"]",
		"reset":"9", "right":"h", "bottom":"v", "stacked":"w"
	}}`
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	m := resize(NewModel(), 80, 24)
	if err := m.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	check := func(want ...string) {
		t.Helper()
		view := ansi.Strip(m.View().Content)
		if strings.Contains(view, "Ctrl+G") {
			t.Errorf("stale menu key: %s", view)
		}
		for _, label := range want {
			if !strings.Contains(view, label) {
				t.Errorf("missing %q in %s", label, view)
			}
		}
	}
	check("Ctrl+O then key", "Ctrl+O e Quit", "f Files", "a Hide", "Ctrl+O Menu")
	m = press(m, "^G", "^O")
	check("Ctrl+O  Panels", "[f Files]", "p System", "e Quit", "9 Reset", "t Focus", "u Refresh", "b Density", "] History")
	m = press(m, "f", "^O", "t")
	if m.filesOpen || m.focus != FocusPanel || m.activePanel != PanelSys {
		t.Fatal("custom Files or focus key did not apply")
	}
	m = press(m, "f")
	check("u Refresh", "c Close panel")
	m = press(m, "c", "Esc", "^O", "a")
	if m.filesOpen || !m.zen {
		t.Fatal("custom close or hide key did not apply")
	}
	m = press(m, "^O", "v")
	if m.bottom == 0 || m.systemOpen || m.filesOpen {
		t.Fatal("swapping layout shortcuts did not work")
	}
	m = press(m, "^O", "h", "^O", "b")
	if m.bottom != 0 || m.systemOpen || !m.filesOpen || m.density != DensityCompact {
		t.Fatal("right or density shortcut did not apply")
	}
	m = press(m, "^O", "9")
	if m.panelLayout != m.startup {
		t.Fatal("custom reset key did not restore the startup layout")
	}
	for _, origin := range []Model{press(m, "^O"), press(m, "^O", "t")} {
		if _, cmd := origin.Update(tea.KeyPressMsg{Code: 'q', Text: "q"}); cmd != nil {
			t.Error("old quit key still active")
		}
		if _, cmd := origin.Update(tea.KeyPressMsg{Code: 'e', Text: "e"}); cmd == nil || cmd() != tea.Quit() {
			t.Error("custom quit key should exit directly")
		}
	}
	if err := os.WriteFile(path, []byte(`{"confirm_quit":true,"shortcuts":{"quit":"e"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	m = NewModel()
	if err := m.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if press(m, "^G", "e").focus != FocusQuitConfirm || press(m, "^G", "Tab", "e").focus != FocusQuitConfirm {
		t.Fatal("opt-in confirmation should apply to both menu and panel exit")
	}
}
