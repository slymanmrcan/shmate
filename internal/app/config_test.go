package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingConfigKeepsDefaultsWithoutWriting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	m := NewModel()
	before := m.visiblePanels()
	if err := m.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if m.visiblePanels() != before || m.activePanel != PanelFiles {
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
		{string(example), panelLayout{true, true, defaultDrawer()}, PanelFiles},
		{`{"files":false}`, panelLayout{false, true, defaultDrawer()}, PanelSys},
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
		if m.panelLayout != test.want || m.activePanel != test.active || m.focus != FocusTerm {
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
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		m := NewModel()
		before := m.startup
		if err := m.LoadConfig(); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%q should report a config error with its path, got %v", data, err)
		}
		if m.panelLayout != before || m.startup != before {
			t.Errorf("partially applied invalid config: %s", data)
		}
	}
}
