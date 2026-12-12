package app

var previewPorts = []struct {
	proto, addr, proc string
	pub               bool
}{
	{"tcp", "0.0.0.0:22", "912/sshd", true},
	{"tcp", "0.0.0.0:80", "1408/nginx", true},
	{"tcp", "0.0.0.0:443", "1408/nginx", true},
	{"tcp", "127.0.0.1:5432", "1190/postgres", false},
}

var previewCommands = []struct {
	cmd, desc string
	risk      bool
}{
	{"ss -tulnp", "listening ports + PIDs", false},
	{"journalctl -u nginx -n 50", "recent nginx logs", false},
	{"df -hT", "mounted filesystems", false},
	{"lsof -i :443", "who holds port 443", false},
	{"rm -rf <path>", "[IRREVERSIBLE]", true},
}

func (m Model) rowCount(kind PanelKind) int {
	switch kind {
	case PanelFiles:
		return len(m.directory.files)
	case PanelPorts:
		return len(previewPorts)
	case PanelCmds:
		return len(previewCommands)
	default:
		return 0
	}
}
