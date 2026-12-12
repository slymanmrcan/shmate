package app

func defaultShortcuts() map[string]string {
	return map[string]string{
		"menu":  "ctrl+g",
		"files": "1", "system": "2", "ports": "3", "disk": "4", "commands": "5",
		"focus": "tab", "hide": "z", "reset": "0", "right": "v", "bottom": "h", "stacked": "s",
		"close": "x", "density": "d", "refresh": "r", "history": "[", "quit": "q",
	}
}
