package app

import (
	"errors"
	"fmt"
	"hash/maphash"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

type shellSession struct {
	cmd     *exec.Cmd
	master  *os.File
	screen  *cvt.Emulator
	done    chan struct{}
	printed []uint64 // fingerprints of complete rows already in the outer terminal
}

type shellOutput struct {
	data []byte
	err  error
}

// StartShell attaches one interactive shell unless running in read-only mode.
// The master stays open across all layout and focus changes.
func (m *Model) StartShell() error {
	if m.readOnly() {
		return nil
	}
	if w, h, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 && h > 0 {
		m.width, m.height = w, h
	}
	path := os.Getenv("SHELL")
	if path == "" {
		path = "/bin/sh"
	}
	cmd := exec.Command(path, "-i")
	cmd.Args[0] = "-" + filepath.Base(path)
	// Only this shell and its descendants should reject a nested shmate.
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "SHMATE_ACTIVE=1")
	size := m.rects().Term
	master, err := pty.StartWithSize(cmd, winsize(size))
	if err != nil {
		return fmt.Errorf("start shell %s: %w", path, err)
	}
	s := &shellSession{
		cmd: cmd, master: master,
		screen: cvt.NewEmulator(size.W, size.H),
		done:   make(chan struct{}),
	}
	m.shell = s
	if m.ssh {
		home, _ := os.UserHomeDir()
		m.showMOTD("/", home)
	}
	// CVT sends key sequences and replies to terminal queries through the
	// same pipe. Drain it even when no keys are pressed.
	go func() {
		_, _ = io.Copy(master, s.screen)
		_ = s.screen.Close()
	}()
	go func() {
		_ = cmd.Wait()
		close(s.done)
	}()
	return nil
}

// CloseShell also runs if the UI exits before the shell.
func (m Model) CloseShell() {
	s := m.shell
	if s == nil {
		return
	}
	_ = s.screen.Close()
	_ = s.cmd.Process.Signal(syscall.SIGHUP)
	_ = s.master.Close()
	select {
	case <-s.done:
	case <-time.After(time.Second):
		_ = s.cmd.Process.Kill()
		<-s.done
	}
}

func winsize(size Rect) *pty.Winsize {
	return &pty.Winsize{Cols: uint16(size.W), Rows: uint16(size.H)}
}

func (s *shellSession) resize(size Rect) error {
	if s.screen.Width() == size.W && s.screen.Height() == size.H {
		return nil
	}
	if err := pty.Setsize(s.master, winsize(size)); err != nil {
		return fmt.Errorf("resize shell: %w", err)
	}
	resizeScreen(s.screen, size)
	return nil
}

func resizeScreen(screen *cvt.Emulator, size Rect) {
	// CVT trims rows from the bottom. Move the prompt into the retained
	// region first, preserving displaced lines in normal scrollback.
	if n := screen.CursorPosition().Y + 1 - size.H; n > 0 && !screen.IsAltScreen() {
		_, _ = screen.WriteString(ansi.ScrollUp(n))
	}
	screen.Resize(size.W, size.H)
}

// Only one read is in flight. Update applies output to the grid in order.
func (s *shellSession) read() tea.Msg {
	buf := make([]byte, 32*1024)
	n, err := s.master.Read(buf)
	return shellOutput{data: buf[:n], err: err}
}

func shellReadError(err error) error {
	// Linux PTYs return EIO when the last slave closes.
	if errors.Is(err, io.EOF) || errors.Is(err, syscall.EIO) {
		return nil
	}
	return fmt.Errorf("read shell: %w", err)
}

// The login shell leads its own process group. A foreground job can take
// over the PTY without switching to the alternate screen (e.g. another ssh).
func (s *shellSession) hasForegroundJob() bool {
	if s.master == nil {
		return false
	}
	group, err := unix.IoctlGetInt(int(s.master.Fd()), unix.TIOCGPGRP)
	return err == nil && group > 0 && group != s.cmd.Process.Pid
}

func (s *shellSession) sendKey(msg tea.KeyPressMsg) {
	key := cvt.KeyPressEvent(msg)
	key.IsRepeat = false
	// CVT drops distinct Ctrl+digits. Keep the modifier in CSI u form
	// instead of sending a bare number or guessing a legacy control byte.
	if key.Mod == tea.ModCtrl && key.Code >= '0' && key.Code <= '9' {
		s.screen.SendText(fmt.Sprintf("\x1b[%d;5u", key.Code))
		return
	}
	s.screen.SendKey(key)
}

// Snapshot the emulator's plain cells, leaving the editable prompt in the
// inline view so it can be replaced on the next visit.
func (s *shellSession) plainOutput() (newRows []string, last string) {
	history := s.screen.Scrollback()
	rows := make([]string, 0, history.Len()+s.screen.Height())
	writeLine := func(line uv.Line) {
		var row strings.Builder
		for i := range line {
			cell := &line[i]
			// Dropping the style of concealed text would reveal it.
			if cell.Style.Attrs&uv.AttrConceal != 0 {
				row.WriteString(strings.Repeat(" ", cell.Width))
			} else {
				row.WriteString(cell.Content)
			}
		}
		rows = append(rows, strings.TrimRight(row.String(), " "))
	}
	for i := range history.Len() {
		writeLine(history.Line(i))
	}
	line := make(uv.Line, s.screen.Width())
	for y := range s.screen.Height() {
		for x := range line {
			line[x] = *s.screen.CellAt(x, y)
		}
		writeLine(line)
	}
	for len(rows) > 0 && rows[len(rows)-1] == "" {
		rows = rows[:len(rows)-1]
	}
	if len(rows) == 0 {
		s.printed = nil
		return nil, ""
	}
	return s.unprintedRows(rows[:len(rows)-1]), rows[len(rows)-1]
}

var outputSeed = maphash.MakeSeed()

// The normal screen survives alternate-screen switches. Remember row
// fingerprints between visits without retaining a second copy of the text.
func (s *shellSession) unprintedRows(rows []string) []string {
	current := make([]uint64, len(rows))
	for i, row := range rows {
		current[i] = maphash.String(outputSeed, row)
	}
	previous := s.printed
	s.printed = current

	// When the ring rolls over, only a suffix of the previous snapshot
	// remains. Compare whole runs so repeated lines within a command survive.
	history := s.screen.Scrollback()
	if history.Len() == history.MaxLines() {
		for n := min(len(previous), len(current)); n > 0; n-- {
			tail := previous[len(previous)-n:]
			if tail[n-1] == current[n-1] && slices.Equal(tail, current[:n]) {
				return rows[n:]
			}
		}
	}
	i := 0
	for i < len(previous) && i < len(current) && previous[i] == current[i] {
		i++
	}
	return rows[i:]
}
