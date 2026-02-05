package main

import (
	"fmt"
	"os"

	"github.com/BujorelActimel/caiet/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var model ui.Model
	var err error

	if len(os.Args) > 1 {
		model, err = ui.NewWithFile(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			os.Exit(1)
		}
	} else {
		model = ui.New()
	}

	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
