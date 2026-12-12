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
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "shmate: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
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
