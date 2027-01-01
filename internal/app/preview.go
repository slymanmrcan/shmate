package app

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

const previewLimit = 64 << 10

type textPreview struct {
	name, text, notice string
	lines              []string
	width, offset      int
	limited            bool
}

type previewLoaded struct {
	request      *textPreview
	text, notice string
	limited      bool
}

func (m *Model) openPreview() tea.Cmd {
	i := m.selectedRow[PanelFiles]
	files := m.visibleFiles()
	if m.readOnly() || m.preview != nil || m.previewLoading || i >= len(files) {
		return nil
	}
	row := files[i]
	if row.openable {
		return m.browse(filepath.Join(m.directory.rawPath, row.rawName), "")
	}
	p := &textPreview{name: row.name, notice: "Loading..."}
	m.preview = p
	if row.regular == nil {
		p.notice = "Regular files only"
		return nil
	}
	m.previewLoading = true
	dir := m.directory.rawPath
	return func() tea.Msg {
		result := readPreview(dir, row.regular)
		result.request = p
		return result
	}
}

func readPreview(dir string, listed os.FileInfo) previewLoaded {
	unavailable := previewLoaded{notice: "Preview unavailable"}
	if !filepath.IsAbs(dir) || listed == nil || !listed.Mode().IsRegular() {
		return unavailable
	}
	// Never reconstruct a path from a sanitized label. A listed file can be
	// replaced by a symlink, FIFO or another regular file before Enter.
	path := filepath.Join(dir, listed.Name())
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_NOCTTY, 0)
	if err != nil {
		return unavailable
	}
	defer f.Close()
	current, err := f.Stat()
	if err != nil || !current.Mode().IsRegular() || !os.SameFile(listed, current) {
		return unavailable
	}
	data, err := io.ReadAll(io.LimitReader(f, previewLimit))
	if err != nil {
		return unavailable
	}
	limited := current.Size() > previewLimit
	if limited {
		// A UTF-8 code point may straddle the byte limit.
		for i := len(data) - 1; i >= max(0, len(data)-utf8.UTFMax); i-- {
			if utf8.RuneStart(data[i]) {
				if !utf8.FullRune(data[i:]) {
					data = data[:i]
				}
				break
			}
		}
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return previewLoaded{notice: "Binary or non-UTF-8"}
	}
	if len(data) == 0 {
		return previewLoaded{notice: "Empty file"}
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\t", "    ")
	text = strings.Map(func(r rune) rune {
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) {
			return '?'
		}
		return r
	}, text)
	return previewLoaded{text: strings.TrimSuffix(text, "\n"), limited: limited}
}

func (r LayoutRects) previewArea() Rect {
	return Rect{W: r.Files.W - 2, H: r.Files.H - 3}
}

func (p *textPreview) wrap(r Rect) {
	if p.notice != "" {
		return
	}
	if w := r.W; p.width != w {
		p.width = w
		p.lines = strings.Split(ansi.Hardwrap(p.text, w, true), "\n")
	}
	p.offset = min(p.offset, max(0, len(p.lines)-r.H))
}

func (p *textPreview) handleKey(key string, r Rect) bool {
	page := max(1, r.H)
	last := max(0, len(p.lines)-page)
	switch key {
	case "j", "down":
		p.offset++
	case "k", "up":
		p.offset--
	case "pgdown":
		p.offset += page
	case "pgup":
		p.offset -= page
	case "g":
		p.offset = 0
	case "G":
		p.offset = last
	default:
		return false
	}
	p.offset = min(last, max(0, p.offset))
	return true
}

func (m Model) renderPreview(w, h int) []string {
	p := m.preview
	rows := []string{m.theme.AccentBld.Render(m.truncate(p.name, w))}
	if p.notice != "" {
		return append(rows, m.theme.Muted.Render(p.notice))
	}
	end := min(p.offset+h-2, len(p.lines))
	label := "Preview"
	if p.limited {
		label = "First 64 KiB"
	}
	position := fmt.Sprintf("%d-%d/%d", p.offset+1, end, len(p.lines))
	if len(label)+len(position)+1 > w {
		position = fmt.Sprintf("%d/%d", end, len(p.lines))
	}
	rows = append(rows, m.justifyLine(m.theme.Muted.Render(label), m.theme.Accent.Render(position), w))
	return append(rows, p.lines[p.offset:end]...)
}
