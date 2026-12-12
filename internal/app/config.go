package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func defaultShortcuts() map[string]string {
	return map[string]string{
		"menu":  "ctrl+g",
		"files": "1", "system": "2", "ports": "3", "disk": "4", "commands": "5",
		"focus": "tab", "hide": "z", "reset": "0", "right": "v", "bottom": "h", "stacked": "s",
		"close": "x", "density": "d", "refresh": "r", "history": "[", "quit": "q",
	}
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
	for name, value := range fields {
		switch name {
		case "files", "system":
			open, ok := value.(bool)
			if !ok {
				return fmt.Errorf("%s: %s must be true or false", path, name)
			}
			switch name {
			case "files":
				layout.filesOpen = open
			case "system":
				layout.systemOpen = open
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
	m.startup = layout
	m.setLayout(m.shortcuts["reset"])
	return nil
}
