package main

import (
	"fmt"
	"os"
	"runtime"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/slymanmrcan/shmate/internal/app"
)

func main() {
	// OpenSSH Match exec only uses the exit status.
	if len(os.Args) == 2 && os.Args[1] == "ghostty-check" {
		if socket := ghosttySocket(); socket == "" {
			os.Exit(1)
		} else if _, err := os.Lstat(socket); !os.IsNotExist(err) {
			os.Exit(1)
		}
		return
	}
	if err := run(os.Args[1:]...); err != nil {
		fmt.Fprintf(os.Stderr, "shmate: %v\n", err)
		os.Exit(1)
	}
}

func parseMode(args []string) (app.Mode, error) {
	mode := app.ModeInteractive
	for _, arg := range args {
		switch arg {
		case "--safe":
			if mode == app.ModeInteractive {
				mode = app.ModeSafe
			}
		case "--production":
			mode = app.ModeProduction
		default:
			return mode, fmt.Errorf("unknown argument %q (see shmate --help)", arg)
		}
	}
	return mode, nil
}

func run(args ...string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println(`Usage: shmate [--safe | --production | --enable-ssh | --disable-ssh | --version | update]
       shmate --enable-ghostty HOST | --disable-ghostty HOST

  shmate               Open an interactive login shell with panels.
  shmate --safe        View read-only panels without starting a shell.
  shmate --production  Same as --safe with a persistent PROD label.
  shmate --version     Print the installed version offline.
  shmate update        Check GitHub and install a newer stable release.
  shmate --enable-ssh  Start on interactive SSH logins for this Bash or Zsh user.
  shmate --disable-ssh Remove the SSH startup block from the login profile.
  shmate --enable-ghostty HOST   Enable native SSH splits for one host on macOS.
  shmate --disable-ghostty HOST  Remove that host's native split rule.
  shmate --panel right|bottom    Read-only split for a shared Linux SSH login.

Default keys:
  Mouse drag         Select text while the shell has focus. Use your terminal's Copy shortcut.
  Ctrl+G             Open the menu and enable panel clicks. Esc returns.
  Ctrl+G then c      Copy the visible shell screen and show it without panels. Esc returns.
  Ctrl+Q             Quit shmate at the shell prompt. In a panel, use q.
  Ctrl+G then q      Quit shmate while another program owns the terminal.
  Ctrl+G twice       Send Ctrl+G to the program in the terminal.
  Y                  Confirm quit. Esc or Enter cancels.`)
		return nil
	}
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("shmate", version())
		return nil
	}
	if len(args) == 1 && args[0] == "update" {
		return update()
	}
	if len(args) == 1 && (args[0] == "--enable-ssh" || args[0] == "--disable-ssh") {
		return configureSSH(args[0] == "--enable-ssh")
	}
	if len(args) == 2 && (args[0] == "--enable-ghostty" || args[0] == "--disable-ghostty") {
		return configureGhostty(args[1], args[0] == "--enable-ghostty")
	}
	if len(args) == 1 && args[0] == "ghostty-split" {
		return splitGhostty()
	}
	if len(args) == 2 && (args[1] == "right" || args[1] == "bottom") {
		switch args[0] {
		case "panel":
			return connectPanel(args[1])
		case "--panel":
			return runPanel(args[1])
		}
	}
	mode, err := parseMode(args)
	if err != nil {
		return err
	}
	if os.Getenv("SHMATE_ACTIVE") == "1" {
		fmt.Fprintln(os.Stderr, "shmate is already running here. Type 'exit' before restarting or open a new terminal tab.")
		return nil
	}
	if !term.IsTerminal(os.Stdout.Fd()) {
		return fmt.Errorf("open shmate in an interactive terminal")
	}
	var options []tea.ProgramOption
	if runtime.GOOS == "darwin" {
		// A launcher can attach stdin to a different terminal than the UI.
		in, inErr := os.Stdin.Stat()
		out, outErr := os.Stdout.Stat()
		if inErr == nil && outErr == nil && !os.SameFile(in, out) {
			tty, err := os.Open("/dev/tty")
			if err != nil {
				return err
			}
			defer tty.Close()
			options = append(options, tea.WithInput(tty))
		}
	}
	model := app.NewModel()
	model.Mode = mode
	if err := model.LoadConfig(); err != nil {
		return err
	}
	if err := model.StartShell(); err != nil {
		return err
	}
	defer model.CloseShell()
	final, err := tea.NewProgram(model, options...).Run()
	if err != nil {
		return err
	}
	return final.(app.Model).Err
}
