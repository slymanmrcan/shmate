package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/slymanmrcan/shmate/internal/app"
)

// OpenSSH starts each session on a shared connection as a child of the
// same sshd process. Only follow a unique sibling login shell, never an
// arbitrary PID from the client or a different connection to the same host.
func loginShell(proc string, parent, self int, shell os.FileInfo) (int, os.FileInfo) {
	children, err := os.ReadFile(fmt.Sprintf("%s/%d/task/%d/children", proc, parent, parent))
	if err != nil || parent <= 1 {
		return 0, nil
	}
	var pid int
	var info os.FileInfo
	for _, child := range strings.Fields(string(children)) {
		id, err := strconv.Atoi(child)
		if err != nil || id <= 1 || id == self {
			continue
		}
		dir := fmt.Sprintf("%s/%d", proc, id)
		meta, err := os.Stat(dir)
		if err != nil || int(meta.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
			continue
		}
		exe, err := os.Stat(dir + "/exe")
		if err != nil || !os.SameFile(exe, shell) {
			continue
		}
		tty, err := os.Readlink(dir + "/fd/0")
		if err != nil || !strings.HasPrefix(tty, "/dev/pts/") {
			continue
		}
		if pid != 0 {
			return 0, nil // another channel may still be starting
		}
		pid, info = id, meta
	}
	return pid, info
}

func runPanel(side string) error {
	if runtime.GOOS != "linux" || os.Getenv("SSH_TTY") == "" || os.Getenv("SSH_CONNECTION") == "" ||
		!term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		return errors.New("a panel requires a shared interactive Linux SSH connection")
	}
	shell, err := os.Stat(os.Getenv("SHELL"))
	if err != nil {
		return err
	}
	parent := os.Getppid()
	var pid int
	var info os.FileInfo
	// The other split may briefly be a shell executing the panel command.
	for range 30 {
		next, meta := loginShell("/proc", parent, os.Getpid(), shell)
		if next != 0 && os.SameFile(info, meta) {
			pid = next
			break
		}
		info = meta
		time.Sleep(50 * time.Millisecond)
	}
	if pid == 0 {
		return errors.New("no unique login shell on this SSH connection")
	}

	model := app.NewModel()
	if err := model.LoadConfig(); err != nil {
		return err
	}
	model.SetPanelView(side, pid)
	program := tea.NewProgram(model)
	// ssh keeps the master alive while any channel is open. End the two
	// extra channels when the original shell exits, including on PID reuse.
	done := make(chan struct{})
	defer close(done)
	go func() {
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				now, err := os.Stat(fmt.Sprintf("/proc/%d", pid))
				if err != nil || !os.SameFile(info, now) || os.Getppid() != parent {
					program.Quit()
					return
				}
			}
		}
	}()
	final, err := program.Run()
	if err != nil {
		return err
	}
	return final.(app.Model).Err
}
