package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"upsolve/internal/store"
	"upsolve/internal/tui"
)

const usage = `upsolve - competitive programming progress tracker (TUI)

usage:
  upsolve          launch the interactive TUI
  upsolve where    print the path to the data file
  upsolve help     show this message

data lives at $UPSOLVE_DATA or ~/.upsolve/data.json.

inside the TUI press ? for a full keyboard reference.
`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "where":
			path, err := store.DataPath()
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Println(path)
			return
		case "help", "-h", "--help":
			fmt.Print(usage)
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown argument: %s\n\n", os.Args[1])
			fmt.Fprint(os.Stderr, usage)
			os.Exit(2)
		}
	}

	model, err := tui.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
