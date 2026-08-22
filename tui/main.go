package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	noColor := os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb"
	for _, arg := range os.Args[1:] {
		if arg == "--no-color" {
			noColor = true
		}
	}

	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}

	// First launch in a project without the hook opens the setup wizard; once
	// completed (or skipped) the dashboard takes over. Bubble Tea restores the
	// terminal on exit (cursor visible, raw mode off), whether the user quits
	// with Ctrl+C, Ctrl+D, or via tea.Quit.
	startInSetup := !loadHookState(cwd).IsConnected
	program := tea.NewProgram(NewModel(cwd, noColor, startInSetup))
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, formatError("TUI failed to start", err.Error()))
		os.Exit(1)
	}
}
