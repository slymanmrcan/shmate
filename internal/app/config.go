package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func defaultShortcuts() map[string]string {
	return map[string]string{
		"menu":  "ctrl+g",
		"files": "1", "system": "2", "ports": "3", "disk": "4", "commands": "5",
		"focus": "tab", "hide": "z", "reset": "0", "right": "v", "bottom": "h", "stacked": "s",
		"close": "x", "density": "d", "refresh": "r", "history": "[", "quit": "q",
	}
}

func readShortcuts(keys map[string]string, value any) error {
	overrides, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("shortcuts must be a JSON object")
	}
	for action, v := range overrides {
		if _, ok := keys[action]; !ok {
			return fmt.Errorf("unknown shortcut %q", action)
		}
		key, ok := v.(string)
		switch {
		case action == "menu":
			key = strings.ToLower(key)
			// Some Ctrl combinations arrive as Backspace, Tab or Enter over SSH.
			if len(key) != 6 || !strings.HasPrefix(key, "ctrl+") || key[5] < 'a' || key[5] > 'z' || strings.ContainsAny(key[5:], "hijm") {
				return fmt.Errorf("shortcuts.menu must be Ctrl+letter (except H, I, J or M)")
			}
		case action == "focus" && strings.EqualFold(key, "tab"):
			key = "tab"
		default:
			if !ok || len(key) != 1 || key[0] < '!' || key[0] > '~' {
				return fmt.Errorf("shortcuts.%s must be a single visible ASCII character", action)
			}
			switch action {
			case "files", "system", "ports", "disk", "commands", "quit", "refresh", "close":
				if strings.ContainsAny(key, "jkgG") {
					return fmt.Errorf("shortcuts.%s conflicts with panel navigation (%s)", action, key)
				}
			}
		}
		keys[action] = key
	}
	// Check after merging so two bindings can be swapped in a single edit.
	used := make(map[string]string)
	for action, key := range keys {
		if other, found := used[key]; found {
			return fmt.Errorf("shortcuts.%s and shortcuts.%s both use %q", action, other, key)
		}
		used[key] = action
	}
	return nil
}

// LoadConfig reads the optional per-user settings before the shell gets its PTY.
// Never read from the working directory or write back session changes.
func (m *Model) LoadConfig() error {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return nil
	}
	path := filepath.Join(home, ".config", "shmate", "config.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if fields == nil {
		return fmt.Errorf("%s: expected a JSON object", path)
	}
	layout := m.startup
	shortcuts := defaultShortcuts()
	confirmQuit := false
	for name, value := range fields {
		switch name {
		case "files", "system", "confirm_quit":
			open, ok := value.(bool)
			if !ok {
				return fmt.Errorf("%s: %s must be true or false", path, name)
			}
			switch name {
			case "files":
				layout.filesOpen = open
			case "system":
				layout.systemOpen = open
			case "confirm_quit":
				confirmQuit = open
			}
		case "shortcuts":
			if err := readShortcuts(shortcuts, value); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		case "bottom":
			switch value {
			case "auto":
				layout.bottom = defaultDrawer()
			case "ports":
				layout.bottom = PanelPorts
			case "disk":
				layout.bottom = PanelDisk
			case "commands":
				layout.bottom = PanelCmds
			case "none":
				layout.bottom = 0
			default:
				return fmt.Errorf("%s: bottom must be auto, ports, disk, commands or none", path)
			}
		default:
			return fmt.Errorf("%s: unknown setting %q", path, name)
		}
	}
	m.startup, m.shortcuts, m.confirmQuit = layout, shortcuts, confirmQuit
	m.setLayout(shortcuts["reset"])
	return nil
}
